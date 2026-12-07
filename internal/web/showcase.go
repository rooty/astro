package web

import (
	"html/template"
	"net/http"
	"strconv"
	"time"

	"astro-service/internal/astro"
	"astro-service/internal/auth"
	"astro-service/internal/calendar"
	"astro-service/internal/domain"
	"astro-service/internal/interpret"
	"astro-service/internal/render"
	"astro-service/internal/version"
)

type skyPageData struct {
	Version        string
	User           *auth.User
	NowFormatted   string
	Result         domain.ChartResult
	WheelSVG       template.HTML
	AspectGridSVG  template.HTML
	Interpretation interpret.Report
}

type retrogradePageData struct {
	Version string
	User    *auth.User
	Year    int
	Report  calendar.RetrogradeYearReport
}

type horoscopePageData struct {
	Version      string
	User         *auth.User
	NowFormatted string
	Forecasts    []calendar.ZodiacForecast
}

type starCatalogItem struct {
	Name    string
	NameRu  string
	LonNow  float64
	Sign    string
}

type catalogPageData struct {
	Version   string
	User      *auth.User
	Signs     [12]astro.SignMeta
	Stars     []starCatalogItem
	Glossary  []calendar.GlossaryTerm
	Arcana    []astro.ArcanaSpec
	Notable   []calendar.BornTodayPerson
	TodayDate string
}

func (s *Server) handleSky(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC()
	alg, _ := s.registry.Get("tropical_placidus")
	res, _ := alg.Calculate(domain.BirthInput{
		Date:      now,
		HasTime:   true,
		Latitude:  55.7558,
		Longitude: 37.6173,
	})
	user, _ := auth.UserFromContext(r.Context())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.tmpl.ExecuteTemplate(w, "sky.html", skyPageData{
		Version:        version.Version,
		User:           user,
		NowFormatted:   now.Format("2006-01-02 15:04 UTC"),
		Result:         res,
		WheelSVG:       template.HTML(render.RenderWheelSVG(res)),
		AspectGridSVG:  template.HTML(render.RenderAspectGridSVG(res)),
		Interpretation: interpret.Build(res),
	})
}

func (s *Server) handleRetrograde(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC()
	year := now.Year()
	if y, err := strconv.Atoi(r.URL.Query().Get("year")); err == nil && y >= 1900 && y <= 2100 {
		year = y
	}
	user, _ := auth.UserFromContext(r.Context())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.tmpl.ExecuteTemplate(w, "retrograde.html", retrogradePageData{
		Version: version.Version,
		User:    user,
		Year:    year,
		Report:  calendar.BuildRetrogradeYear(year, now),
	})
}

func (s *Server) handleHoroscope(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC()
	user, _ := auth.UserFromContext(r.Context())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.tmpl.ExecuteTemplate(w, "horoscope.html", horoscopePageData{
		Version:      version.Version,
		User:         user,
		NowFormatted: now.Format("2006-01-02"),
		Forecasts:    calendar.BuildZodiacHoroscope(now),
	})
}

func (s *Server) handleCatalog(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC()
	jd := astro.JulianDay(now)
	stars := make([]starCatalogItem, 0, len(astro.BrightStars))
	for _, st := range astro.BrightStars {
		lon := astro.StarLongitude(st, jd)
		sign := astro.Signs[int(lon/30.0)%12]
		stars = append(stars, starCatalogItem{
			Name:   st.Name,
			NameRu: st.NameRu,
			LonNow: lon,
			Sign:   sign.Symbol + " " + sign.Name,
		})
	}
	arcana := make([]astro.ArcanaSpec, 0, 22)
	for i := 1; i <= 22; i++ {
		arcana = append(arcana, astro.LookupArcana(i))
	}
	user, _ := auth.UserFromContext(r.Context())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.tmpl.ExecuteTemplate(w, "catalog.html", catalogPageData{
		Version:   version.Version,
		User:      user,
		Signs:     astro.Signs,
		Stars:     stars,
		Glossary:  calendar.GlossaryTerms,
		Arcana:    arcana,
		Notable:   calendar.NotableForDate(now),
		TodayDate: now.Format("02.01.2006"),
	})
}
