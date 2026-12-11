package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"astro-service/internal/ai"
	"astro-service/internal/auth"
	"astro-service/internal/forecasts"
	"astro-service/internal/version"
)

type everydayPageData struct {
	Version       string
	User          *auth.User
	Date          string
	CardSystem    string
	CardMode      string
	Question      string
	ActiveTab     string
	AIConfigured  bool
	Forecast      forecasts.EverydayForecast
	LeadingBlanks []int
	PrevMonthDate string
	NextMonthDate string
	Error         string
}

func (s *Server) registerEverydayForecastRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /forecasts/everyday", s.handleEverydayForecastPage)
	mux.HandleFunc("POST /api/forecasts/everyday", s.handleAPIEverydayForecast)
	mux.HandleFunc("POST /api/forecasts/dream", s.handleAPIDreamInterpret)
}

func parseEverydayDate(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Now().UTC(), nil
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

func leadingCalendarBlanks(year, month int) []int {
	first := time.Date(year, time.Month(month), 1, 12, 0, 0, 0, time.UTC)
	wd := int(first.Weekday())
	if wd == 0 {
		wd = 7 // Monday = 1 .. Sunday = 7
	}
	var blanks []int
	for b := 1; b < wd; b++ {
		blanks = append(blanks, b)
	}
	return blanks
}

func (s *Server) handleEverydayForecastPage(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	user, _ := auth.UserFromContext(r.Context())

	date, err := parseEverydayDate(q.Get("date"))
	var errMsg string
	if err != nil {
		errMsg = "Неверный формат даты (ожидается ГГГГ-ММ-ДД), показан прогноз на сегодня."
		date = time.Now().UTC()
	}

	sys := strings.ToLower(strings.TrimSpace(q.Get("system")))
	if sys == "" {
		sys = "tarot"
	}
	mode := strings.ToLower(strings.TrimSpace(q.Get("mode")))
	if mode == "" {
		mode = "daily"
	}
	question := strings.TrimSpace(q.Get("question"))
	tab := strings.TrimSpace(q.Get("tab"))
	if tab == "" {
		tab = "lunar"
	}

	fc, fcErr := forecasts.BuildEverydayForecast(forecasts.EverydayRequest{
		Date:       date,
		CardSystem: sys,
		CardMode:   mode,
		Question:   question,
	})
	if fcErr != nil {
		errMsg = fcErr.Error()
		fc, _ = forecasts.BuildEverydayForecast(forecasts.EverydayRequest{
			Date:       date,
			CardSystem: "tarot",
			CardMode:   "daily",
		})
		sys = "tarot"
		mode = "daily"
	}

	firstOfMonth := time.Date(date.Year(), date.Month(), 1, 12, 0, 0, 0, time.UTC)
	prevMonth := firstOfMonth.AddDate(0, -1, 0).Format("2006-01-02")
	nextMonth := firstOfMonth.AddDate(0, 1, 0).Format("2006-01-02")

	data := everydayPageData{
		Version:       version.Version,
		User:          user,
		Date:          fc.Date,
		CardSystem:    sys,
		CardMode:      mode,
		Question:      question,
		ActiveTab:     tab,
		AIConfigured:  ai.Configured(),
		Forecast:      fc,
		LeadingBlanks: leadingCalendarBlanks(fc.LunarMonth.Year, fc.LunarMonth.Month),
		PrevMonthDate: prevMonth,
		NextMonthDate: nextMonth,
		Error:         errMsg,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.tmpl.ExecuteTemplate(w, "forecast_everyday.html", data)
}

func (s *Server) handleAPIEverydayForecast(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Date       string `json:"date,omitempty"`
		CardSystem string `json:"card_system,omitempty"`
		CardMode   string `json:"card_mode,omitempty"`
		Question   string `json:"question,omitempty"`
		ProfileID  string `json:"profile_id,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	date, err := parseEverydayDate(req.Date)
	if err != nil {
		http.Error(w, "invalid date format, expected YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	fc, err := forecasts.BuildEverydayForecast(forecasts.EverydayRequest{
		Date:       date,
		CardSystem: req.CardSystem,
		CardMode:   req.CardMode,
		Question:   req.Question,
		ProfileID:  req.ProfileID,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(fc)
}

func (s *Server) handleAPIDreamInterpret(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text  string `json:"text"`
		Mood  string `json:"mood,omitempty"`
		Date  string `json:"date,omitempty"`
		UseAI *bool  `json:"use_ai,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	date, err := parseEverydayDate(req.Date)
	if err != nil {
		http.Error(w, "invalid date format, expected YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	res, err := forecasts.InterpretDream(r.Context(), forecasts.DreamRequest{
		Text:  req.Text,
		Mood:  req.Mood,
		Date:  date,
		UseAI: req.UseAI,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(res)
}
