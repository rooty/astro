package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"astro-service/internal/ai"
	"astro-service/internal/auth"
	"astro-service/internal/calendar"
	"astro-service/internal/store"
	"astro-service/internal/version"
)

type calendarGoalOption struct {
	ID   string
	Name string
}

type calendarPageData struct {
	Version       string
	User          *auth.User
	Profiles      []store.Profile
	ActiveProfile *store.Profile
	ProfileID     string
	Year          int
	Month         int
	PrevYear      int
	PrevMonth     int
	NextYear      int
	NextMonth     int
	Goal          string
	Goals         []calendarGoalOption
	Calendar      calendar.MonthCalendar
	LeadingBlanks []int
}

func (s *Server) buildCalendarFromRequest(r *http.Request) (calendarPageData, *store.Profile) {
	q := r.URL.Query()
	user, _ := auth.UserFromContext(r.Context())
	ownerEmail := ""
	if user != nil {
		ownerEmail = user.Email
	}

	now := time.Now().UTC()
	year := now.Year()
	month := int(now.Month())
	if y, err := strconv.Atoi(q.Get("year")); err == nil && y >= 1900 && y <= 2100 {
		year = y
	}
	if m, err := strconv.Atoi(q.Get("month")); err == nil && m >= 1 && m <= 12 {
		month = m
	}
	goal := strings.TrimSpace(q.Get("goal"))
	if goal == "" {
		goal = "general"
	}
	profileID := strings.TrimSpace(q.Get("profile_id"))

	var profiles []store.Profile
	var activeProfile *store.Profile
	var birthPtr *time.Time
	if s.store != nil {
		profiles = s.store.ListProfiles(ownerEmail)
		if profileID != "" {
			if p, ok := s.store.GetProfile(ownerEmail, profileID); ok {
				activeProfile = &p
				if p.Base.DatesRaw != "" {
					loc, _ := loadLocation(p.Base.Timezone)
					if inps, err := parseDatesList(p.Base.DatesRaw, loc, p.Base.Lat, p.Base.Lon); err == nil && len(inps) > 0 {
						t := inps[0].Date
						birthPtr = &t
					}
				}
			}
		}
	}

	cal := calendar.BuildMonthCalendar(year, month, birthPtr, goal)

	prevY, prevM := year, month-1
	if prevM < 1 {
		prevM = 12
		prevY--
	}
	nextY, nextM := year, month+1
	if nextM > 12 {
		nextM = 1
		nextY++
	}

	var blanks []int
	if len(cal.Days) > 0 {
		for b := 1; b < cal.Days[0].Weekday; b++ {
			blanks = append(blanks, b)
		}
	}

	goals := make([]calendarGoalOption, 0, len(calendar.GoalOptions))
	for _, g := range calendar.GoalOptions {
		goals = append(goals, calendarGoalOption{ID: g.ID, Name: g.Name})
	}

	return calendarPageData{
		Version:       version.Version,
		User:          user,
		Profiles:      profiles,
		ActiveProfile: activeProfile,
		ProfileID:     profileID,
		Year:          year,
		Month:         month,
		PrevYear:      prevY,
		PrevMonth:     prevM,
		NextYear:      nextY,
		NextMonth:     nextM,
		Goal:          goal,
		Goals:         goals,
		Calendar:      cal,
		LeadingBlanks: blanks,
	}, activeProfile
}

func (s *Server) handleCalendar(w http.ResponseWriter, r *http.Request) {
	data, _ := s.buildCalendarFromRequest(r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.tmpl.ExecuteTemplate(w, "calendar.html", data)
}

func (s *Server) handleCalendarICS(w http.ResponseWriter, r *http.Request) {
	data, activeProfile := s.buildCalendarFromRequest(r)
	profName := ""
	if activeProfile != nil {
		profName = activeProfile.Name
	}
	ics := calendar.RenderICS(data.Calendar, profName)
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="astro-calendar-%04d-%02d.ics"`, data.Year, data.Month))
	_, _ = w.Write([]byte(ics))
}

func (s *Server) handleAPIAIInterpret(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ReportMD string `json:"report_md"`
		Question string `json:"question,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.ReportMD) == "" {
		http.Error(w, "report_md is required", http.StatusBadRequest)
		return
	}
	client := ai.NewClientFromEnv()
	text, err := client.Synthesize(r.Context(), req.ReportMD, req.Question)
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]string{"synthesis": text})
}
