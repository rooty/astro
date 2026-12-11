package web

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"astro-service/internal/auth"
	"astro-service/internal/domain"
	"astro-service/internal/forecasts"
	"astro-service/internal/store"
	"astro-service/internal/version"
)

type periodicPageData struct {
	Version       string
	User          *auth.User
	Profiles      []store.Profile
	ActiveProfile *store.Profile
	ProfileID     string
	BirthDate     string
	TargetDate    string
	Timezone      string
	Lat           string
	Lon           string
	ActiveTab     string
	IsDefaultDemo bool
	Error         string
	Report        *forecasts.PeriodicReport
}

type periodicAPIRequest struct {
	ProfileID  string  `json:"profile_id"`
	BirthDate  string  `json:"birth_date"`
	TargetDate string  `json:"target_date"`
	Timezone   string  `json:"tz"`
	Lat        float64 `json:"lat"`
	Lon        float64 `json:"lon"`
}

func (s *Server) registerPeriodicForecastRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /forecasts/periodic", s.handlePeriodicForecastPage)
	mux.HandleFunc("POST /api/forecasts/periodic", s.handleAPIPeriodicForecast)
}

func (s *Server) handlePeriodicForecastPage(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	user, _ := auth.UserFromContext(r.Context())
	ownerEmail := ""
	if user != nil {
		ownerEmail = user.Email
	}

	profileID := strings.TrimSpace(q.Get("profile_id"))
	birthRaw := strings.TrimSpace(q.Get("birth_date"))
	targetRaw := strings.TrimSpace(q.Get("target_date"))
	tzRaw := strings.TrimSpace(q.Get("tz"))
	if tzRaw == "" {
		tzRaw = "UTC"
	}
	latRaw := strings.TrimSpace(q.Get("lat"))
	lonRaw := strings.TrimSpace(q.Get("lon"))
	activeTab := strings.TrimSpace(q.Get("tab"))
	if activeTab == "" {
		activeTab = "day"
	}

	var profiles []store.Profile
	var activeProfile *store.Profile
	if s.store != nil {
		profiles = s.store.ListProfiles(ownerEmail)
		if profileID != "" {
			if p, ok := s.store.GetProfile(ownerEmail, profileID); ok {
				activeProfile = &p
				if birthRaw == "" && p.Base.DatesRaw != "" {
					lines := strings.Split(strings.TrimSpace(p.Base.DatesRaw), "\n")
					if len(lines) > 0 {
						birthRaw = strings.TrimSpace(lines[0])
					}
				}
				if q.Get("tz") == "" && p.Base.Timezone != "" {
					tzRaw = p.Base.Timezone
				}
				if latRaw == "" && p.Base.Lat != 0 {
					latRaw = strconv.FormatFloat(p.Base.Lat, 'f', 4, 64)
				}
				if lonRaw == "" && p.Base.Lon != 0 {
					lonRaw = strconv.FormatFloat(p.Base.Lon, 'f', 4, 64)
				}
			}
		}
	}

	isDemo := false
	if birthRaw == "" {
		birthRaw = "1992-07-14 09:30"
		isDemo = true
	}
	if targetRaw == "" {
		targetRaw = time.Now().UTC().Format("2006-01-02")
	}
	if latRaw == "" {
		latRaw = "55.7558"
	}
	if lonRaw == "" {
		lonRaw = "37.6173"
	}

	data := periodicPageData{
		Version:       version.Version,
		User:          user,
		Profiles:      profiles,
		ActiveProfile: activeProfile,
		ProfileID:     profileID,
		BirthDate:     birthRaw,
		TargetDate:    targetRaw,
		Timezone:      tzRaw,
		Lat:           latRaw,
		Lon:           lonRaw,
		ActiveTab:     activeTab,
		IsDefaultDemo: isDemo,
	}

	report, errMsg := s.computePeriodicFromParams(birthRaw, targetRaw, tzRaw, latRaw, lonRaw)
	if errMsg != "" {
		data.Error = errMsg
	} else {
		data.Report = &report
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.tmpl.ExecuteTemplate(w, "forecast_periodic.html", data)
}

func (s *Server) handleAPIPeriodicForecast(w http.ResponseWriter, r *http.Request) {
	var req periodicAPIRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writePeriodicJSONError(w, http.StatusBadRequest, "некорректный JSON-запрос")
		return
	}

	user, _ := auth.UserFromContext(r.Context())
	ownerEmail := ""
	if user != nil {
		ownerEmail = user.Email
	}

	birthRaw := strings.TrimSpace(req.BirthDate)
	tzRaw := strings.TrimSpace(req.Timezone)
	if tzRaw == "" {
		tzRaw = "UTC"
	}
	lat := req.Lat
	lon := req.Lon

	if req.ProfileID != "" && s.store != nil {
		if p, ok := s.store.GetProfile(ownerEmail, strings.TrimSpace(req.ProfileID)); ok {
			if birthRaw == "" && p.Base.DatesRaw != "" {
				lines := strings.Split(strings.TrimSpace(p.Base.DatesRaw), "\n")
				if len(lines) > 0 {
					birthRaw = strings.TrimSpace(lines[0])
				}
			}
			if req.Timezone == "" && p.Base.Timezone != "" {
				tzRaw = p.Base.Timezone
			}
			if lat == 0 && p.Base.Lat != 0 {
				lat = p.Base.Lat
			}
			if lon == 0 && p.Base.Lon != 0 {
				lon = p.Base.Lon
			}
		}
	}

	if birthRaw == "" {
		writePeriodicJSONError(w, http.StatusBadRequest, "укажите birth_date или profile_id")
		return
	}
	if err := validateCoordinates(lat, lon); err != nil {
		writePeriodicJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	loc, err := loadLocation(tzRaw)
	if err != nil {
		writePeriodicJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	birthInp, err := parseSingleDate(birthRaw, loc, lat, lon)
	if err != nil {
		writePeriodicJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	targetTime := time.Now().UTC()
	if strings.TrimSpace(req.TargetDate) != "" {
		tInp, err := parseSingleDate(req.TargetDate, loc, lat, lon)
		if err != nil {
			writePeriodicJSONError(w, http.StatusBadRequest, "неверный формат target_date: "+err.Error())
			return
		}
		targetTime = tInp.Date
	}

	solarChart := s.computeSolarReturnChart(birthInp, targetTime)
	report, err := forecasts.ComputePeriodicReport(forecasts.PeriodicRequest{
		BirthDate:  birthInp.Date,
		TargetDate: targetTime,
		Latitude:   lat,
		Longitude:  lon,
		HasTime:    birthInp.HasTime,
	}, solarChart)
	if err != nil {
		writePeriodicJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(report)
}

func (s *Server) computePeriodicFromParams(birthRaw, targetRaw, tzRaw, latRaw, lonRaw string) (forecasts.PeriodicReport, string) {
	loc, err := loadLocation(tzRaw)
	if err != nil {
		return forecasts.PeriodicReport{}, err.Error()
	}
	lat, err := parseCoordinate(latRaw, -90, 90, "некорректная широта (ожидается от -90 до 90)")
	if err != nil {
		return forecasts.PeriodicReport{}, err.Error()
	}
	lon, err := parseCoordinate(lonRaw, -180, 180, "некорректная долгота (ожидается от -180 до 180)")
	if err != nil {
		return forecasts.PeriodicReport{}, err.Error()
	}
	birthInp, err := parseSingleDate(birthRaw, loc, lat, lon)
	if err != nil {
		return forecasts.PeriodicReport{}, err.Error()
	}
	targetTime := time.Now().UTC()
	if strings.TrimSpace(targetRaw) != "" {
		tInp, err := parseSingleDate(targetRaw, loc, lat, lon)
		if err != nil {
			return forecasts.PeriodicReport{}, "неверный формат целевой даты: " + err.Error()
		}
		targetTime = tInp.Date
	}

	solarChart := s.computeSolarReturnChart(birthInp, targetTime)
	rep, err := forecasts.ComputePeriodicReport(forecasts.PeriodicRequest{
		BirthDate:  birthInp.Date,
		TargetDate: targetTime,
		Latitude:   lat,
		Longitude:  lon,
		HasTime:    birthInp.HasTime,
	}, solarChart)
	if err != nil {
		return forecasts.PeriodicReport{}, err.Error()
	}
	return rep, ""
}

func (s *Server) computeSolarReturnChart(birthInp domain.BirthInput, targetTime time.Time) *domain.ChartResult {
	if s.registry == nil {
		return nil
	}
	alg, ok := s.registry.Get("solar_return")
	if !ok {
		return nil
	}
	inp := birthInp
	inp.EventDate = &targetTime
	res, err := alg.Calculate(inp)
	if err != nil {
		return nil
	}
	return &res
}

func writePeriodicJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
