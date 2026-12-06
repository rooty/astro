package web

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"astro-service/internal/algorithms"
	"astro-service/internal/auth"
	"astro-service/internal/domain"
	"astro-service/internal/geo"
	"astro-service/internal/render"
	"astro-service/internal/store"
)

//go:embed templates/index.html
var templateFS embed.FS

// Server handles HTTP requests for the astrology web service.
type Server struct {
	registry *algorithms.Registry
	tmpl     *template.Template
	auth     *auth.Manager
	store    *store.Store
}

// SetStore attaches a persistent profile/calculation store to the server.
func (s *Server) SetStore(st *store.Store) {
	s.store = st
}

// NewServer creates a new Server with parsed templates and optional Google auth manager.
func NewServer(reg *algorithms.Registry, authMgr ...*auth.Manager) (*Server, error) {
	tmpl, err := template.ParseFS(templateFS, "templates/index.html")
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
	mux.HandleFunc("POST /profiles", s.handleCreateProfile)
	mux.HandleFunc("POST /calculations/delete", s.handleDeleteCalculation)
	mux.HandleFunc("GET /export/svg", s.handleExportSVG)
	mux.HandleFunc("GET /export/csv", s.handleExportCSV)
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
	ProfileID       string
	DatesRaw        string
	Algo            string
	City            string
	Lat             string
	Lon             string
	ShowWheel       bool
	ShowBalance     bool
	ShowPositions   bool
	ShowAspects     bool
	ShowDispositors bool
}

type renderedResult struct {
	Chart         domain.ChartResult
	DateFormatted string
	DateQuery     string
	WheelSVG      template.HTML
	BalanceSVG    template.HTML
}

type pageData struct {
	User             *auth.User
	Profiles         []store.Profile
	ActiveProfile    *store.Profile
	ActiveCalcID     string
	SavedNotice      string
	Algorithms       []domain.AlgorithmInfo
	SelectedAlgoDesc string
	Form             formState
	Results          []renderedResult
	Error            string
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	datesRaw := strings.TrimSpace(q.Get("dates"))
	if datesRaw == "" {
		datesRaw = "1992-07-14 09:30\n1988-11-03 18:15"
	}

	algoID := q.Get("algo")
	if algoID == "" {
		algoID = "tropical_equal"
	}

	latStr := q.Get("lat")
	lonStr := q.Get("lon")
	cityStr := q.Get("city")
	if latStr == "" && lonStr == "" {
		latStr = "55.7558"
		lonStr = "37.6173"
		if cityStr == "" {
			cityStr = "Москва"
		}
	} else {
		if latStr == "" {
			latStr = "55.7558"
		}
		if lonStr == "" {
			lonStr = "37.6173"
		}
	}

	reports := q["reports"]
	showWheel, showBalance, showPositions, showAspects, showDispositors := true, true, true, true, true
	if len(reports) > 0 {
		showWheel, showBalance, showPositions, showAspects, showDispositors = false, false, false, false, false
		for _, rep := range reports {
			switch rep {
			case "wheel":
				showWheel = true
			case "balance":
				showBalance = true
			case "positions":
				showPositions = true
			case "aspects":
				showAspects = true
			case "dispositors":
				showDispositors = true
			}
		}
	}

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

	data := pageData{
		User:          user,
		Profiles:      profiles,
		ActiveProfile: activeProfile,
		ActiveCalcID:  calcID,
		Algorithms:    s.registry.List(),
		Form: formState{
			ProfileID:       profileID,
			DatesRaw:        datesRaw,
			Algo:            algoID,
			City:            cityStr,
			Lat:             latStr,
			Lon:             lonStr,
			ShowWheel:       showWheel,
			ShowBalance:     showBalance,
			ShowPositions:   showPositions,
			ShowAspects:     showAspects,
			ShowDispositors: showDispositors,
		},
	}

	if activeProfile != nil && calcID != "" {
		for _, sc := range activeProfile.Calculations {
			if sc.ID == calcID {
				data.Results = append(data.Results, toRenderedResult(sc.Result))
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

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		data.Error = "Некорректная широта"
		s.renderPage(w, http.StatusBadRequest, data)
		return
	}
	lon, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		data.Error = "Некорректная долгота"
		s.renderPage(w, http.StatusBadRequest, data)
		return
	}

	inputs, err := parseDatesList(datesRaw, lat, lon)
	if err != nil {
		data.Error = err.Error()
		s.renderPage(w, http.StatusBadRequest, data)
		return
	}

	savedCount := 0
	shouldSave := s.store != nil && activeProfile != nil && q.Has("dates")
	for _, inp := range inputs {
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
		data.Results = append(data.Results, toRenderedResult(res))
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

func toRenderedResult(res domain.ChartResult) renderedResult {
	dateFmt := res.Input.Date.Format("2006-01-02 15:04 UTC")
	if !res.Input.HasTime {
		dateFmt = res.Input.Date.Format("2006-01-02") + " (полдень UTC)"
	}
	return renderedResult{
		Chart:         res,
		DateFormatted: dateFmt,
		DateQuery:     url.QueryEscape(res.Input.Date.Format("2006-01-02 15:04")),
		WheelSVG:      template.HTML(render.RenderWheelSVG(res)),
		BalanceSVG:    template.HTML(render.RenderBalanceSVG(res)),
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
	p, err := s.store.CreateProfile(s.currentOwnerEmail(r), r.FormValue("name"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/?profile_id="+url.QueryEscape(p.ID), http.StatusSeeOther)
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
	_ = s.tmpl.Execute(w, data)
}

func (s *Server) handleExportSVG(w http.ResponseWriter, r *http.Request) {
	res, err := s.calculateFromQuery(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	kind := r.URL.Query().Get("kind")
	var svg string
	switch kind {
	case "balance":
		svg = render.RenderBalanceSVG(res)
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
	kind := r.URL.Query().Get("kind")
	var csvData string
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
	Dates     []string `json:"dates"`
	Algorithm string   `json:"algorithm"`
	Latitude  float64  `json:"latitude"`
	Longitude float64  `json:"longitude"`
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

	results := make([]domain.ChartResult, 0, len(req.Dates))
	for _, raw := range req.Dates {
		inp, err := parseSingleDate(raw, req.Latitude, req.Longitude)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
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
	lat, _ := strconv.ParseFloat(q.Get("lat"), 64)
	lon, _ := strconv.ParseFloat(q.Get("lon"), 64)
	inp, err := parseSingleDate(q.Get("date"), lat, lon)
	if err != nil {
		return domain.ChartResult{}, err
	}
	return alg.Calculate(inp)
}

func parseDatesList(raw string, lat, lon float64) ([]domain.BirthInput, error) {
	lines := strings.Split(raw, "\n")
	var inputs []domain.BirthInput
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		inp, err := parseSingleDate(line, lat, lon)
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

func parseSingleDate(raw string, lat, lon float64) (domain.BirthInput, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return domain.BirthInput{}, fmt.Errorf("пустая дата рождения")
	}
	if t, err := time.Parse("2006-01-02 15:04", raw); err == nil {
		return domain.BirthInput{
			Date:      t.UTC(),
			HasTime:   true,
			Latitude:  lat,
			Longitude: lon,
		}, nil
	}
	if t, err := time.Parse("2006-01-02", raw); err == nil {
		return domain.BirthInput{
			Date:      t.Add(12 * time.Hour).UTC(),
			HasTime:   false,
			Latitude:  lat,
			Longitude: lon,
		}, nil
	}
	return domain.BirthInput{}, fmt.Errorf("неверный формат даты %q (ожидается ГГГГ-ММ-ДД или ГГГГ-ММ-ДД ЧЧ:ММ)", raw)
}
