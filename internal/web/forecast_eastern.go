package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"astro-service/internal/auth"
	"astro-service/internal/forecasts"
	"astro-service/internal/store"
	"astro-service/internal/version"
)

type easternForecastPageData struct {
	Version       string
	User          *auth.User
	Profiles      []store.Profile
	ProfileID     string
	BirthDate     string
	TargetDate    string
	Timezone      string
	PersonName    string
	TimeUnknown   bool
	Error         string
	Forecast      *forecasts.EasternNumerologyForecast
	ForecastJSON  string
}

type apiEasternForecastRequest struct {
	BirthDate   string `json:"birth_date"`
	TargetDate  string `json:"target_date,omitempty"`
	Timezone    string `json:"timezone,omitempty"`
	TimeUnknown bool   `json:"time_unknown,omitempty"`
	PersonName  string `json:"person_name,omitempty"`
}

func (s *Server) registerEasternForecastRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /forecasts/eastern", s.handleEasternForecastPage)
	mux.HandleFunc("POST /api/forecasts/eastern", s.handleAPIEasternForecast)
}

func (s *Server) handleEasternForecastPage(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	user, _ := auth.UserFromContext(r.Context())
	ownerEmail := ""
	if user != nil {
		ownerEmail = user.Email
	}

	profileID := strings.TrimSpace(q.Get("profile_id"))
	birthRaw := strings.TrimSpace(q.Get("birth_date"))
	targetRaw := strings.TrimSpace(q.Get("target_date"))
	tzRaw := strings.TrimSpace(q.Get("timezone"))
	personName := strings.TrimSpace(q.Get("person_name"))
	timeUnknown := q.Get("time_unknown") == "1" || strings.EqualFold(q.Get("time_unknown"), "true") || q.Get("time_unknown") == "on"

	var profiles []store.Profile
	if s.store != nil {
		profiles = s.store.ListProfiles(ownerEmail)
		if profileID != "" && birthRaw == "" {
			if p, ok := s.store.GetProfile(ownerEmail, profileID); ok {
				if p.Base.DatesRaw != "" {
					lines := strings.Split(p.Base.DatesRaw, "\n")
					if len(lines) > 0 {
						birthRaw = strings.TrimSpace(lines[0])
					}
				}
				if tzRaw == "" {
					tzRaw = p.Base.Timezone
				}
				if personName == "" {
					personName = p.Name
				}
			}
		}
	}

	if birthRaw == "" {
		birthRaw = "1992-07-14 09:30"
	}
	if tzRaw == "" {
		tzRaw = "UTC"
	}
	if targetRaw == "" {
		targetRaw = time.Now().UTC().Format("2006-01-02")
	}

	data := easternForecastPageData{
		Version:     version.Version,
		User:        user,
		Profiles:    profiles,
		ProfileID:   profileID,
		BirthDate:   birthRaw,
		TargetDate:  targetRaw,
		Timezone:    tzRaw,
		PersonName:  personName,
		TimeUnknown: timeUnknown,
	}

	loc, err := loadLocation(tzRaw)
	if err != nil {
		data.Error = err.Error()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = s.tmpl.ExecuteTemplate(w, "forecast_eastern.html", data)
		return
	}

	birthInp, err := parseSingleDate(birthRaw, loc, 0, 0)
	if err != nil {
		data.Error = "Некорректная дата рождения: " + err.Error()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = s.tmpl.ExecuteTemplate(w, "forecast_eastern.html", data)
		return
	}

	targetInp, err := parseSingleDate(targetRaw, loc, 0, 0)
	if err != nil {
		data.Error = "Некорректная дата прогноза: " + err.Error()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = s.tmpl.ExecuteTemplate(w, "forecast_eastern.html", data)
		return
	}

	res := forecasts.CalculateEasternNumerology(forecasts.EasternNumerologyRequest{
		BirthDate:      birthInp.Date,
		LocalBirthDate: birthInp.LocalDate,
		TargetDate:     targetInp.Date,
		TimeUnknown:    timeUnknown || !birthInp.HasTime,
		PersonName:     personName,
	})
	data.Forecast = &res
	if rawJSON, err := json.Marshal(res); err == nil {
		data.ForecastJSON = string(rawJSON)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.tmpl.ExecuteTemplate(w, "forecast_eastern.html", data)
}

func (s *Server) handleAPIEasternForecast(w http.ResponseWriter, r *http.Request) {
	var req apiEasternForecastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "некорректный JSON-запрос")
		return
	}
	if strings.TrimSpace(req.BirthDate) == "" {
		writeJSONError(w, http.StatusBadRequest, "поле birth_date обязательно")
		return
	}
	loc, err := loadLocation(req.Timezone)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	birthInp, err := parseSingleDate(req.BirthDate, loc, 0, 0)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "некорректная дата рождения: "+err.Error())
		return
	}
	targetDate := time.Now().UTC()
	if strings.TrimSpace(req.TargetDate) != "" {
		targetInp, err := parseSingleDate(req.TargetDate, loc, 0, 0)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "некорректная дата прогноза: "+err.Error())
			return
		}
		targetDate = targetInp.Date
	}

	res := forecasts.CalculateEasternNumerology(forecasts.EasternNumerologyRequest{
		BirthDate:      birthInp.Date,
		LocalBirthDate: birthInp.LocalDate,
		TargetDate:     targetDate,
		TimeUnknown:    req.TimeUnknown || !birthInp.HasTime,
		PersonName:     req.PersonName,
	})

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(res)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
