package web

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"astro-service/internal/ai"
	"astro-service/internal/algorithms"
	"astro-service/internal/auth"
	"astro-service/internal/domain"
	"astro-service/internal/geo"
	"astro-service/internal/interpret"
	"astro-service/internal/render"
	"astro-service/internal/store"
	"astro-service/internal/tgbot"
	"astro-service/internal/version"
)

//go:embed templates/*.html
var templateFS embed.FS

// Server handles HTTP requests for the astrology web service.
type Server struct {
	registry *algorithms.Registry
	tmpl     *template.Template
	auth     *auth.Manager
	store    *store.Store
	tgBot    *tgbot.Bot
}

// SetStore attaches a persistent profile/calculation store to the server.
func (s *Server) SetStore(st *store.Store) {
	s.store = st
}

// SetTelegramBot attaches an optional Telegram Bot client for status & test messages.
func (s *Server) SetTelegramBot(b *tgbot.Bot) {
	s.tgBot = b
}

// NewServer creates a new Server with parsed templates and optional Google auth manager.
func NewServer(reg *algorithms.Registry, authMgr ...*auth.Manager) (*Server, error) {
	tmpl, err := template.ParseFS(templateFS, "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("parse template: %w", err)
	}
	var mgr *auth.Manager
	if len(authMgr) > 0 {
		mgr = authMgr[0]
	}
	return &Server{
		registry: reg,
		tmpl:     tmpl,
		auth:     mgr,
	}, nil
}

// Routes returns the configured http.Handler.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", s.handleIndex)
	mux.HandleFunc("GET /guide", s.handleGuide)
	mux.HandleFunc("GET /calendar", s.handleCalendar)
	mux.HandleFunc("GET /calendar/ics", s.handleCalendarICS)
	mux.HandleFunc("GET /sky", s.handleSky)
	mux.HandleFunc("GET /retrograde", s.handleRetrograde)
	mux.HandleFunc("GET /horoscope", s.handleHoroscope)
	mux.HandleFunc("GET /catalog", s.handleCatalog)
	mux.HandleFunc("GET /telegram", s.handleTelegramPage)
	mux.HandleFunc("POST /telegram/test", s.handleTelegramTest)
	mux.HandleFunc("GET /api/telegram/status", s.handleAPITelegramStatus)
	mux.HandleFunc("POST /api/ai/interpret", s.handleAPIAIInterpret)
	mux.HandleFunc("GET /divination", s.handleDivination)
	mux.HandleFunc("POST /divination/note", s.handleDivinationNote)
	mux.HandleFunc("POST /divination", s.handleDivination)
	mux.HandleFunc("POST /divination/delete", s.handleDeleteDivination)
	mux.HandleFunc("POST /divination/share", s.handleShareDivination)
	mux.HandleFunc("POST /divination/unshare", s.handleUnshareDivination)
	mux.HandleFunc("GET /share-div/{token}", s.handlePublicDivinationShare)
	mux.HandleFunc("GET /share-div/{token}/svg", s.handlePublicDivinationShareSVG)
	mux.HandleFunc("GET /share-div/{token}/md", s.handlePublicDivinationShareMD)
	mux.HandleFunc("POST /api/divination", s.handleAPIDivination)
	mux.HandleFunc("POST /profiles", s.handleCreateProfile)
	mux.HandleFunc("POST /profiles/base", s.handleUpdateProfileBase)
	mux.HandleFunc("POST /calculations/delete", s.handleDeleteCalculation)
	mux.HandleFunc("POST /calculations/share", s.handleShareCalculation)
	mux.HandleFunc("POST /calculations/unshare", s.handleUnshareCalculation)
	mux.HandleFunc("GET /share/{token}", s.handlePublicShare)
	mux.HandleFunc("GET /share/{token}/svg", s.handlePublicShareSVG)
	mux.HandleFunc("GET /share/{token}/csv", s.handlePublicShareCSV)
	mux.HandleFunc("GET /share/{token}/md", s.handlePublicShareMD)
	mux.HandleFunc("GET /export/svg", s.handleExportSVG)
	mux.HandleFunc("GET /export/csv", s.handleExportCSV)
	mux.HandleFunc("GET /export/md", s.handleExportMD)
	mux.HandleFunc("GET /api/cities", s.handleAPICities)
	mux.HandleFunc("GET /api/profiles", s.handleAPIProfiles)
	mux.HandleFunc("POST /api/profiles", s.handleAPICreateProfile)
	mux.HandleFunc("POST /api/generate", s.handleAPIGenerate)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	if s.auth != nil {
		mux.HandleFunc("GET /auth/login", s.auth.HandleLogin)
		mux.HandleFunc("GET /auth/google/start", s.auth.HandleGoogleStart)
		mux.HandleFunc("GET /auth/google/callback", s.auth.HandleGoogleCallback)
		mux.HandleFunc("GET /auth/logout", s.auth.HandleLogout)
		mux.HandleFunc("POST /auth/logout", s.auth.HandleLogout)
		return s.auth.Middleware(mux)
	}
	return mux
}

type formState struct {
	ProfileID        string
	PartnerProfileID string
	PartnerDate      string
	DatesRaw         string
	EventDate        string
	TimeUnknown      bool
	Algo             string
	City             string
	Timezone         string
	Lat              string
	Lon              string
	ShowWheel        bool
	ShowBalance      bool
	ShowAspectGrid   bool
	ShowPositions    bool
	ShowAspects      bool
	ShowDispositors  bool
	ShowStructure    bool
	ShowInterpret    bool
}

type renderedResult struct {
	Chart            domain.ChartResult
	DateFormatted    string
	DateQuery        string
	NatalWheelSVG    template.HTML
	BiWheelSVG       template.HTML
	WheelSVG         template.HTML
	BalanceSVG       template.HTML
	AspectGridSVG    template.HTML
	DestinyMatrixSVG template.HTML
	AstrocartoSVG    template.HTML
	BaZiSVG          template.HTML
	PythagorasSVG    template.HTML
	ReportMD         string
	Interpretation   interpret.Report
}

type pageData struct {
	Version          string
	User             *auth.User
	AIEnabled        bool
	Profiles         []store.Profile
	ActiveProfile    *store.Profile
	ActiveCalcID     string
	SavedNotice      string
	Algorithms       []domain.AlgorithmInfo
	Timezones        []geo.TimezoneOption
	SelectedAlgoDesc string
	Form             formState
	Results          []renderedResult
	Error            string
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	user, _ := auth.UserFromContext(r.Context())
	ownerEmail := ""
	if user != nil {
		ownerEmail = user.Email
	}

	profileID := strings.TrimSpace(q.Get("profile_id"))
	calcID := strings.TrimSpace(q.Get("calc_id"))

	var profiles []store.Profile
	var activeProfile *store.Profile
	if s.store != nil {
		profiles = s.store.ListProfiles(ownerEmail)
		if profileID != "" {
			if p, ok := s.store.GetProfile(ownerEmail, profileID); ok {
				activeProfile = &p
			}
		}
	}

	datesRaw := strings.TrimSpace(q.Get("dates"))
	if datesRaw == "" && activeProfile != nil && activeProfile.Base.DatesRaw != "" {
		datesRaw = activeProfile.Base.DatesRaw
	}
	if datesRaw == "" {
		datesRaw = "1992-07-14 09:30\n1988-11-03 18:15"
	}

	algoID := q.Get("algo")
	if algoID == "" {
		algoID = "tropical_equal"
	}

	eventDateStr := strings.TrimSpace(q.Get("event_date"))
	if eventDateStr == "" {
		eventDateStr = time.Now().Format("2006-01-02")
	}
	timeUnknown := q.Get("time_unknown") == "1" || q.Get("time_unknown") == "true" || q.Get("time_unknown") == "on"
	partnerProfileID := strings.TrimSpace(q.Get("partner_profile_id"))
	partnerDateStr := strings.TrimSpace(q.Get("partner_date"))

	latStr := q.Get("lat")
	lonStr := q.Get("lon")
	cityStr := q.Get("city")
	tzStr := strings.TrimSpace(q.Get("tz"))

	if activeProfile != nil && !q.Has("lat") && !q.Has("lon") {
		if activeProfile.Base.City != "" || activeProfile.Base.Timezone != "" || activeProfile.Base.Lat != 0 || activeProfile.Base.Lon != 0 {
			cityStr = activeProfile.Base.City
			tzStr = activeProfile.Base.Timezone
			latStr = fmt.Sprintf("%.4f", activeProfile.Base.Lat)
			lonStr = fmt.Sprintf("%.4f", activeProfile.Base.Lon)
		}
	}

	if latStr == "" && lonStr == "" {
		latStr = "55.7558"
		lonStr = "37.6173"
		if cityStr == "" {
			cityStr = "Москва"
		}
		if tzStr == "" {
			tzStr = "Europe/Moscow"
		}
	} else {
		if latStr == "" {
			latStr = "55.7558"
		}
		if lonStr == "" {
			lonStr = "37.6173"
		}
		if tzStr == "" {
			tzStr = "UTC"
		}
	}

	reports := q["reports"]
	showWheel, showBalance, showAspectGrid, showPositions, showAspects, showDispositors, showStructure, showInterpret := true, true, true, true, true, true, true, true
	if len(reports) > 0 {
		showWheel, showBalance, showAspectGrid, showPositions, showAspects, showDispositors, showStructure, showInterpret = false, false, false, false, false, false, false, false
		for _, rep := range reports {
			switch rep {
			case "wheel":
				showWheel = true
			case "balance":
				showBalance = true
			case "aspect_grid":
				showAspectGrid = true
			case "positions":
				showPositions = true
			case "aspects":
				showAspects = true
			case "dispositors":
				showDispositors = true
			case "structure":
				showStructure = true
			case "interpret":
				showInterpret = true
			}
		}
	}

	data := pageData{
		Version:       version.Version,
		User:          user,
		AIEnabled:     ai.Configured(),
		Profiles:      profiles,
		ActiveProfile: activeProfile,
		ActiveCalcID:  calcID,
		Algorithms:    s.registry.List(),
		Timezones:     geo.Timezones(),
		Form: formState{
			ProfileID:        profileID,
			PartnerProfileID: partnerProfileID,
			PartnerDate:      partnerDateStr,
			DatesRaw:         datesRaw,
			EventDate:        eventDateStr,
			TimeUnknown:      timeUnknown,
			Algo:             algoID,
			City:             cityStr,
			Timezone:         tzStr,
			Lat:              latStr,
			Lon:              lonStr,
			ShowWheel:        showWheel,
			ShowBalance:      showBalance,
			ShowAspectGrid:   showAspectGrid,
			ShowPositions:    showPositions,
			ShowAspects:      showAspects,
			ShowDispositors:  showDispositors,
			ShowStructure:    showStructure,
			ShowInterpret:    showInterpret,
		},
	}
	if q.Get("base_saved") == "1" && activeProfile != nil {
		data.SavedNotice = fmt.Sprintf("База пользователя «%s» сохранена.", activeProfile.Name)
	}

	loc, err := loadLocation(tzStr)
	if err != nil {
		data.Error = fmt.Sprintf("Неизвестный часовой пояс: %s", tzStr)
		s.renderPage(w, http.StatusBadRequest, data)
		return
	}

	if activeProfile != nil && calcID != "" {
		for _, sc := range activeProfile.Calculations {
			if sc.ID == calcID {
				data.Results = append(data.Results, toRenderedResult(sc.Result, loc))
				data.Form.Algo = sc.AlgorithmID
				if alg, ok := s.registry.Get(sc.AlgorithmID); ok {
					data.SelectedAlgoDesc = alg.Info().Description
				}
				s.renderPage(w, http.StatusOK, data)
				return
			}
		}
	}

	alg, ok := s.registry.Get(algoID)
	if !ok {
		data.Error = fmt.Sprintf("Неизвестный алгоритм: %s", algoID)
		s.renderPage(w, http.StatusBadRequest, data)
		return
	}
	data.SelectedAlgoDesc = alg.Info().Description

	lat, err := parseCoordinate(latStr, -90, 90, "Некорректная широта")
	if err != nil {
		data.Error = err.Error()
		s.renderPage(w, http.StatusBadRequest, data)
		return
	}
	lon, err := parseCoordinate(lonStr, -180, 180, "Некорректная долгота")
	if err != nil {
		data.Error = err.Error()
		s.renderPage(w, http.StatusBadRequest, data)
		return
	}

	inputs, err := parseDatesList(datesRaw, loc, lat, lon)
	if err != nil {
		data.Error = err.Error()
		s.renderPage(w, http.StatusBadRequest, data)
		return
	}
	var eventPtr *time.Time
	if evInp, evErr := parseSingleDate(eventDateStr, loc, lat, lon); evErr == nil {
		eventPtr = &evInp.Date
	}

	var partnerPtr *time.Time
	localPartnerDate := ""
	if partnerProfileID != "" && s.store != nil {
		if pp, ok := s.store.GetProfile(ownerEmail, partnerProfileID); ok && pp.Base.DatesRaw != "" {
			pLoc, _ := loadLocation(pp.Base.Timezone)
			if pInputs, pErr := parseDatesList(pp.Base.DatesRaw, pLoc, pp.Base.Lat, pp.Base.Lon); pErr == nil && len(pInputs) > 0 {
				t := pInputs[0].Date
				partnerPtr = &t
				localPartnerDate = pInputs[0].LocalDate
			}
		}
	}
	if partnerPtr == nil && partnerDateStr != "" {
		if pInp, pErr := parseSingleDate(partnerDateStr, loc, lat, lon); pErr == nil {
			partnerPtr = &pInp.Date
			localPartnerDate = pInp.LocalDate
		}
	}

	personName := strings.TrimSpace(q.Get("person_name"))
	if personName == "" && activeProfile != nil {
		personName = activeProfile.Name
	}

	savedCount := 0
	shouldSave := s.store != nil && activeProfile != nil && (q.Has("dates") || q.Get("run") == "1")
	for _, inp := range inputs {
		inp.EventDate = eventPtr
		inp.PartnerDate = partnerPtr
		inp.LocalPartnerDate = localPartnerDate
		inp.PersonName = personName
		if timeUnknown {
			inp.TimeUnknown = true
		}
		res, err := alg.Calculate(inp)
		if err != nil {
			data.Error = err.Error()
			s.renderPage(w, http.StatusBadRequest, data)
			return
		}
		if shouldSave {
			if _, err := s.store.AddCalculation(ownerEmail, activeProfile.ID, cityStr, res); err == nil {
				savedCount++
			}
		}
		data.Results = append(data.Results, toRenderedResult(res, loc))
	}
	if savedCount > 0 {
		if p, ok := s.store.GetProfile(ownerEmail, activeProfile.ID); ok {
			data.ActiveProfile = &p
			data.Profiles = s.store.ListProfiles(ownerEmail)
		}
		data.SavedNotice = fmt.Sprintf("Сохранено расчётов в профиль «%s»: %d", activeProfile.Name, savedCount)
	}

	s.renderPage(w, http.StatusOK, data)
}

func toRenderedResult(res domain.ChartResult, loc *time.Location) renderedResult {
	utcTime := res.Input.Date.UTC()
	if loc == nil {
		loc = time.UTC
	}
	localTime := utcTime.In(loc)
	var dateFmt string
	if !res.Input.HasTime {
		dateFmt = localTime.Format("2006-01-02") + " (полдень " + loc.String() + ")"
	} else if loc.String() == "UTC" {
		dateFmt = utcTime.Format("2006-01-02 15:04 UTC")
	} else {
		dateFmt = fmt.Sprintf("%s (%s / %s UTC)", localTime.Format("2006-01-02 15:04"), loc.String(), utcTime.Format("15:04"))
	}
	return renderedResult{
		Chart:            res,
		DateFormatted:    dateFmt,
		DateQuery:        url.QueryEscape(utcTime.Format("2006-01-02 15:04")),
		NatalWheelSVG:    template.HTML(render.RenderNatalWheelSVG(res)),
		BiWheelSVG:       template.HTML(render.RenderBiWheelSVG(res)),
		WheelSVG:         template.HTML(render.RenderWheelSVG(res)),
		BalanceSVG:       template.HTML(render.RenderBalanceSVG(res)),
		AspectGridSVG:    template.HTML(render.RenderAspectGridSVG(res)),
		DestinyMatrixSVG: template.HTML(render.RenderDestinyMatrixSVG(res)),
		AstrocartoSVG:    template.HTML(render.RenderAstrocartoSVG(res)),
		BaZiSVG:          template.HTML(render.RenderBaZiSVG(res)),
		PythagorasSVG:    template.HTML(render.RenderPythagorasSVG(res)),
		ReportMD:         render.RenderMarkdown(res),
		Interpretation:   interpret.Build(res),
	}
}

func (s *Server) currentOwnerEmail(r *http.Request) string {
	if u, ok := auth.UserFromContext(r.Context()); ok {
		return u.Email
	}
	return ""
}

func (s *Server) handleCreateProfile(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.Error(w, "store is not configured", http.StatusServiceUnavailable)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	var lat, lon float64
	if raw := strings.TrimSpace(r.FormValue("lat")); raw != "" {
		var err error
		lat, err = parseCoordinate(raw, -90, 90, "некорректная широта")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
	if raw := strings.TrimSpace(r.FormValue("lon")); raw != "" {
		var err error
		lon, err = parseCoordinate(raw, -180, 180, "некорректная долгота")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
	base := store.ProfileBase{
		DatesRaw: strings.TrimSpace(r.FormValue("dates")),
		City:     strings.TrimSpace(r.FormValue("city")),
		Timezone: strings.TrimSpace(r.FormValue("tz")),
		Lat:      lat,
		Lon:      lon,
	}
	p, err := s.store.CreateProfile(s.currentOwnerEmail(r), r.FormValue("name"), base)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/?profile_id="+url.QueryEscape(p.ID), http.StatusSeeOther)
}

func (s *Server) handleUpdateProfileBase(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.Error(w, "store is not configured", http.StatusServiceUnavailable)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	profileID := strings.TrimSpace(r.FormValue("profile_id"))
	lat, err := parseCoordinate(r.FormValue("lat"), -90, 90, "некорректная широта")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	lon, err := parseCoordinate(r.FormValue("lon"), -180, 180, "некорректная долгота")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	base := store.ProfileBase{
		DatesRaw: strings.TrimSpace(r.FormValue("dates")),
		City:     strings.TrimSpace(r.FormValue("city")),
		Timezone: strings.TrimSpace(r.FormValue("tz")),
		Lat:      lat,
		Lon:      lon,
	}
	if err := s.store.UpdateProfileBase(s.currentOwnerEmail(r), profileID, base); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/?profile_id="+url.QueryEscape(profileID)+"&base_saved=1", http.StatusSeeOther)
}

func (s *Server) handleDeleteCalculation(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.Error(w, "store is not configured", http.StatusServiceUnavailable)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	profileID := r.FormValue("profile_id")
	calcID := r.FormValue("calc_id")
	if err := s.store.DeleteCalculation(s.currentOwnerEmail(r), profileID, calcID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/?profile_id="+url.QueryEscape(profileID), http.StatusSeeOther)
}

func (s *Server) handleAPIProfiles(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.Error(w, "store is not configured", http.StatusServiceUnavailable)
		return
	}
	profiles := s.store.ListProfiles(s.currentOwnerEmail(r))
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(profiles)
}

func (s *Server) handleAPICreateProfile(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.Error(w, "store is not configured", http.StatusServiceUnavailable)
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	p, err := s.store.CreateProfile(s.currentOwnerEmail(r), req.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(p)
}

func (s *Server) renderPage(w http.ResponseWriter, status int, data pageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = s.tmpl.ExecuteTemplate(w, "index.html", data)
}

type guidePageData struct {
	Version             string
	Algorithms          []domain.AlgorithmInfo
	SampleWheelSVG      template.HTML
	SampleBalanceSVG    template.HTML
	SampleBiWheelSVG    template.HTML
	SampleAspectGridSVG template.HTML
	SampleMatrixSVG     template.HTML
}

func (s *Server) handleGuide(w http.ResponseWriter, r *http.Request) {
	alg, _ := s.registry.Get("tropical_placidus")
	sampleRes, _ := alg.Calculate(domain.BirthInput{
		Date:      time.Date(1992, 7, 14, 6, 30, 0, 0, time.UTC),
		HasTime:   true,
		Latitude:  55.7558,
		Longitude: 37.6173,
	})
	transitAlg, _ := s.registry.Get("transit")
	evDate := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	transitRes, _ := transitAlg.Calculate(domain.BirthInput{
		Date:      time.Date(1992, 7, 14, 6, 30, 0, 0, time.UTC),
		EventDate: &evDate,
		HasTime:   true,
		Latitude:  55.7558,
		Longitude: 37.6173,
	})
	matAlg, _ := s.registry.Get("destiny_matrix")
	matRes, _ := matAlg.Calculate(domain.BirthInput{
		Date:      time.Date(1992, 7, 14, 12, 0, 0, 0, time.UTC),
		LocalDate: "1992-07-14",
		EventDate: &evDate,
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.tmpl.ExecuteTemplate(w, "guide.html", guidePageData{
		Version:             version.Version,
		Algorithms:          s.registry.List(),
		SampleWheelSVG:      template.HTML(render.RenderWheelSVG(sampleRes)),
		SampleBalanceSVG:    template.HTML(render.RenderBalanceSVG(sampleRes)),
		SampleBiWheelSVG:    template.HTML(render.RenderBiWheelSVG(transitRes)),
		SampleAspectGridSVG: template.HTML(render.RenderAspectGridSVG(sampleRes)),
		SampleMatrixSVG:     template.HTML(render.RenderDestinyMatrixSVG(matRes)),
	})
}

func (s *Server) handleShareCalculation(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.Error(w, "store is not configured", http.StatusServiceUnavailable)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	profileID := r.FormValue("profile_id")
	calcID := r.FormValue("calc_id")
	if _, err := s.store.EnableShare(s.currentOwnerEmail(r), profileID, calcID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/?profile_id="+url.QueryEscape(profileID)+"&calc_id="+url.QueryEscape(calcID), http.StatusSeeOther)
}

func (s *Server) handleUnshareCalculation(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.Error(w, "store is not configured", http.StatusServiceUnavailable)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	profileID := r.FormValue("profile_id")
	calcID := r.FormValue("calc_id")
	if err := s.store.RevokeShare(s.currentOwnerEmail(r), profileID, calcID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/?profile_id="+url.QueryEscape(profileID), http.StatusSeeOther)
}

type sharePageData struct {
	Version       string
	Token         string
	ProfileName   string
	City          string
	DateFormatted string
	Result        renderedResult
}

func (s *Server) handlePublicShare(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.NotFound(w, r)
		return
	}
	token := r.PathValue("token")
	profileName, calc, ok := s.store.GetByShareToken(token)
	if !ok {
		http.NotFound(w, r)
		return
	}
	rendered := toRenderedResult(calc.Result, time.UTC)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.tmpl.ExecuteTemplate(w, "share.html", sharePageData{
		Version:       version.Version,
		Token:         token,
		ProfileName:   profileName,
		City:          calc.City,
		DateFormatted: rendered.DateFormatted,
		Result:        rendered,
	})
}

func (s *Server) handlePublicShareSVG(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.NotFound(w, r)
		return
	}
	_, calc, ok := s.store.GetByShareToken(r.PathValue("token"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	writeSVG(w, r.URL.Query().Get("kind"), calc.Result)
}

func (s *Server) handlePublicShareCSV(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.NotFound(w, r)
		return
	}
	_, calc, ok := s.store.GetByShareToken(r.PathValue("token"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	writeCSV(w, r.URL.Query().Get("kind"), calc.Result)
}

func (s *Server) handlePublicShareMD(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.NotFound(w, r)
		return
	}
	_, calc, ok := s.store.GetByShareToken(r.PathValue("token"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	writeMD(w, calc.Result)
}

func (s *Server) handleExportMD(w http.ResponseWriter, r *http.Request) {
	res, err := s.calculateFromQuery(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeMD(w, res)
}

func writeMD(w http.ResponseWriter, res domain.ChartResult) {
	md := render.RenderMarkdown(res)
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="astro-%s.md"`, res.AlgorithmID))
	_, _ = w.Write([]byte(md))
}

func (s *Server) handleExportSVG(w http.ResponseWriter, r *http.Request) {
	res, err := s.calculateFromQuery(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeSVG(w, r.URL.Query().Get("kind"), res)
}

func writeSVG(w http.ResponseWriter, kind string, res domain.ChartResult) {
	var svg string
	switch kind {
	case "balance":
		svg = render.RenderBalanceSVG(res)
	case "aspect_grid":
		svg = render.RenderAspectGridSVG(res)
	case "destiny_matrix":
		svg = render.RenderDestinyMatrixSVG(res)
		if svg == "" {
			svg = render.RenderWheelSVG(res)
		}
	case "astrocarto":
		svg = render.RenderAstrocartoSVG(res)
		if svg == "" {
			svg = render.RenderWheelSVG(res)
		}
	case "bazi":
		svg = render.RenderBaZiSVG(res)
		if svg == "" {
			svg = render.RenderWheelSVG(res)
		}
	case "pythagoras":
		svg = render.RenderPythagorasSVG(res)
		if svg == "" {
			svg = render.RenderWheelSVG(res)
		}
	case "biwheel":
		svg = render.RenderBiWheelSVG(res)
		if svg == "" {
			svg = render.RenderWheelSVG(res)
		}
	case "natal_wheel":
		svg = render.RenderNatalWheelSVG(res)
		if svg == "" {
			svg = render.RenderWheelSVG(res)
		}
	default:
		kind = "wheel"
		svg = render.RenderWheelSVG(res)
	}
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="astro-%s-%s.svg"`, kind, res.AlgorithmID))
	_, _ = w.Write([]byte(svg))
}

func (s *Server) handleExportCSV(w http.ResponseWriter, r *http.Request) {
	res, err := s.calculateFromQuery(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeCSV(w, r.URL.Query().Get("kind"), res)
}

func writeCSV(w http.ResponseWriter, kind string, res domain.ChartResult) {
	var csvData string
	var err error
	switch kind {
	case "aspects":
		csvData, err = render.RenderAspectsCSV(res)
	default:
		kind = "positions"
		csvData, err = render.RenderPositionsCSV(res)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="astro-%s-%s.csv"`, kind, res.AlgorithmID))
	_, _ = w.Write([]byte(csvData))
}

func (s *Server) handleAPICities(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	results := geo.Search(query, 10)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(results)
}

type apiGenerateRequest struct {
	Dates       []string `json:"dates"`
	EventDate   string   `json:"event_date,omitempty"`
	PartnerDate string   `json:"partner_date,omitempty"`
	TimeUnknown bool     `json:"time_unknown,omitempty"`
	Algorithm   string   `json:"algorithm"`
	Timezone    string   `json:"timezone"`
	Latitude    float64  `json:"latitude"`
	Longitude   float64  `json:"longitude"`
}

func (s *Server) handleAPIGenerate(w http.ResponseWriter, r *http.Request) {
	var req apiGenerateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if req.Algorithm == "" {
		req.Algorithm = "tropical_equal"
	}
	alg, ok := s.registry.Get(req.Algorithm)
	if !ok {
		http.Error(w, fmt.Sprintf("unknown algorithm: %s", req.Algorithm), http.StatusBadRequest)
		return
	}
	if len(req.Dates) == 0 {
		http.Error(w, "dates array is required", http.StatusBadRequest)
		return
	}
	if err := validateCoordinates(req.Latitude, req.Longitude); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	loc, err := loadLocation(req.Timezone)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var eventPtr *time.Time
	if strings.TrimSpace(req.EventDate) != "" {
		if evInp, evErr := parseSingleDate(req.EventDate, loc, req.Latitude, req.Longitude); evErr == nil {
			eventPtr = &evInp.Date
		}
	}
	var partnerPtr *time.Time
	localPartner := ""
	if strings.TrimSpace(req.PartnerDate) != "" {
		if pInp, pErr := parseSingleDate(req.PartnerDate, loc, req.Latitude, req.Longitude); pErr == nil {
			partnerPtr = &pInp.Date
			localPartner = pInp.LocalDate
		}
	}

	results := make([]domain.ChartResult, 0, len(req.Dates))
	for _, raw := range req.Dates {
		inp, err := parseSingleDate(raw, loc, req.Latitude, req.Longitude)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		inp.EventDate = eventPtr
		inp.PartnerDate = partnerPtr
		inp.LocalPartnerDate = localPartner
		if req.TimeUnknown {
			inp.TimeUnknown = true
		}
		res, err := alg.Calculate(inp)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		results = append(results, res)
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"algorithm": alg.Info(),
		"results":   results,
	})
}

func (s *Server) calculateFromQuery(r *http.Request) (domain.ChartResult, error) {
	q := r.URL.Query()
	algoID := q.Get("algo")
	if algoID == "" {
		algoID = "tropical_equal"
	}
	alg, ok := s.registry.Get(algoID)
	if !ok {
		return domain.ChartResult{}, fmt.Errorf("unknown algorithm: %s", algoID)
	}
	var lat, lon float64
	if raw := strings.TrimSpace(q.Get("lat")); raw != "" {
		var err error
		lat, err = parseCoordinate(raw, -90, 90, "invalid latitude")
		if err != nil {
			return domain.ChartResult{}, err
		}
	}
	if raw := strings.TrimSpace(q.Get("lon")); raw != "" {
		var err error
		lon, err = parseCoordinate(raw, -180, 180, "invalid longitude")
		if err != nil {
			return domain.ChartResult{}, err
		}
	}
	// DateQuery is always passed in UTC from the rendered result links
	inp, err := parseSingleDate(q.Get("date"), time.UTC, lat, lon)
	if err != nil {
		return domain.ChartResult{}, err
	}
	if evRaw := strings.TrimSpace(q.Get("event_date")); evRaw != "" {
		if evInp, evErr := parseSingleDate(evRaw, time.UTC, lat, lon); evErr == nil {
			inp.EventDate = &evInp.Date
		}
	}
	if pRaw := strings.TrimSpace(q.Get("partner_date")); pRaw != "" {
		if pInp, pErr := parseSingleDate(pRaw, time.UTC, lat, lon); pErr == nil {
			inp.PartnerDate = &pInp.Date
			inp.LocalPartnerDate = pInp.LocalDate
		}
	}
	if q.Get("time_unknown") == "1" {
		inp.TimeUnknown = true
	}
	return alg.Calculate(inp)
}

func loadLocation(tzName string) (*time.Location, error) {
	tzName = strings.TrimSpace(tzName)
	if tzName == "" || strings.EqualFold(tzName, "UTC") {
		return time.UTC, nil
	}
	if strings.HasPrefix(strings.ToUpper(tzName), "UTC") {
		offStr := strings.TrimSpace(tzName[3:])
		offHours, err := strconv.Atoi(offStr)
		if err == nil && offHours >= -12 && offHours <= 14 {
			return time.FixedZone(tzName, offHours*3600), nil
		}
	}
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		return nil, fmt.Errorf("неизвестный часовой пояс %q", tzName)
	}
	return loc, nil
}

func parseDatesList(raw string, loc *time.Location, lat, lon float64) ([]domain.BirthInput, error) {
	lines := strings.Split(raw, "\n")
	var inputs []domain.BirthInput
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		inp, err := parseSingleDate(line, loc, lat, lon)
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, inp)
	}
	if len(inputs) == 0 {
		return nil, fmt.Errorf("укажите хотя бы одну дату рождения")
	}
	return inputs, nil
}

func parseSingleDate(raw string, loc *time.Location, lat, lon float64) (domain.BirthInput, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return domain.BirthInput{}, fmt.Errorf("пустая дата рождения")
	}
	if loc == nil {
		loc = time.UTC
	}
	// Support explicit offset in the line itself (e.g. "1992-07-14 09:30 +04:00" or RFC3339)
	for _, layout := range []string{"2006-01-02 15:04 -07:00", "2006-01-02 15:04 Z07:00", time.RFC3339} {
		if t, err := time.Parse(layout, raw); err == nil {
			return domain.BirthInput{
				Date:      t.UTC(),
				LocalDate: t.Format("2006-01-02"),
				HasTime:   true,
				Latitude:  lat,
				Longitude: lon,
			}, nil
		}
	}
	if t, err := time.ParseInLocation("2006-01-02 15:04", raw, loc); err == nil {
		return domain.BirthInput{
			Date:      t.UTC(),
			LocalDate: t.Format("2006-01-02"),
			HasTime:   true,
			Latitude:  lat,
			Longitude: lon,
		}, nil
	}
	if t, err := time.ParseInLocation("2006-01-02", raw, loc); err == nil {
		return domain.BirthInput{
			Date:      t.Add(12 * time.Hour).UTC(),
			LocalDate: t.Format("2006-01-02"),
			HasTime:   false,
			Latitude:  lat,
			Longitude: lon,
		}, nil
	}
	return domain.BirthInput{}, fmt.Errorf("неверный формат даты %q (ожидается ГГГГ-ММ-ДД или ГГГГ-ММ-ДД ЧЧ:ММ)", raw)
}

func validateCoordinates(lat, lon float64) error {
	if math.IsNaN(lat) || math.IsInf(lat, 0) || lat < -90 || lat > 90 {
		return fmt.Errorf("invalid latitude: must be a finite number between -90 and 90")
	}
	if math.IsNaN(lon) || math.IsInf(lon, 0) || lon < -180 || lon > 180 {
		return fmt.Errorf("invalid longitude: must be a finite number between -180 and 180")
	}
	return nil
}

func parseCoordinate(raw string, min, max float64, label string) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < min || v > max {
		return 0, fmt.Errorf("%s", label)
	}
	return v, nil
}
