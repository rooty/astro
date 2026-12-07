package web

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"astro-service/internal/astro"
	"astro-service/internal/auth"
	"astro-service/internal/divination"
	"astro-service/internal/store"
	"astro-service/internal/version"
)

type divStatEntry struct {
	Name  string
	Count int
}

type divinationProfileStats struct {
	Total           int
	TopCards        []divStatEntry
	DominantElement string
}

type divinationPageData struct {
	Version       string
	User          *auth.User
	Profiles      []store.Profile
	ActiveProfile *store.Profile
	Stats         *divinationProfileStats
	System        string
	Spread        string
	RuneTradition string
	ManualCards   string
	Question      string
	Mode          string
	AllowReversed bool
	IncludeWyrd   bool
	SpreadsJSON   template.JS
	Result        *divination.DivinationResult
	ResultSVG     template.HTML
	BindruneHTML  template.HTML
	ResultMD      string
	RevealAll     bool
	Error         string
	SavedNotice   string
}

type shareDivinationPageData struct {
	Version     string
	Token       string
	ProfileName string
	Result      divination.DivinationResult
	ResultSVG   template.HTML
}

func (s *Server) handleDivination(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	ownerEmail := ""
	if user != nil {
		ownerEmail = user.Email
	}

	if r.Method == http.MethodPost {
		_ = r.ParseForm()
	}
	param := func(k string) string {
		if r.Method == http.MethodPost {
			if v := r.FormValue(k); v != "" {
				return v
			}
		}
		return r.URL.Query().Get(k)
	}

	profileID := strings.TrimSpace(param("profile_id"))
	divID := strings.TrimSpace(param("div_id"))
	system := strings.TrimSpace(param("system"))
	if system == "" {
		system = "tarot"
	}
	spread := strings.TrimSpace(param("spread"))
	question := strings.TrimSpace(param("question"))
	mode := strings.TrimSpace(param("mode"))
	if mode == "" {
		mode = "live"
	}
	allowReversed := param("allow_reversed") == "1" || param("allow_reversed") == "true" || param("allow_reversed") == "on"
	includeWyrd := param("include_wyrd") == "1" || param("include_wyrd") == "true" || param("include_wyrd") == "on"
	runeTradition := strings.TrimSpace(param("rune_tradition"))
	manualCardsRaw := strings.TrimSpace(param("manual_cards"))
	if r.Method == http.MethodGet && !r.URL.Query().Has("run") && divID == "" {
		allowReversed = true
	}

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

	spreadsBytes, _ := json.Marshal(divination.AllSpreads())
	data := divinationPageData{
		Version:       version.Version,
		User:          user,
		Profiles:      profiles,
		ActiveProfile: activeProfile,
		Stats:         computeDivinationStats(activeProfile),
		System:        system,
		Spread:        spread,
		RuneTradition: runeTradition,
		ManualCards:   manualCardsRaw,
		Question:      question,
		Mode:          mode,
		AllowReversed: allowReversed,
		IncludeWyrd:   includeWyrd,
		SpreadsJSON:   template.JS(spreadsBytes),
	}

	if activeProfile != nil && divID != "" {
		for _, sd := range activeProfile.Divinations {
			if sd.ID == divID {
				resCopy := sd.Result
				data.Result = &resCopy
				data.System = resCopy.System
				data.Spread = resCopy.Spread
				data.Question = resCopy.Question
				data.Mode = resCopy.Mode
				data.ResultSVG = template.HTML(divination.RenderDivinationSVG(resCopy))
				data.BindruneHTML = template.HTML(resCopy.BindruneSVG)
				data.ResultMD = divination.RenderDivinationMarkdown(resCopy)
				data.RevealAll = true
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_ = s.tmpl.ExecuteTemplate(w, "divination.html", data)
				return
			}
		}
	}

	if r.Method == http.MethodPost || r.URL.Query().Get("run") == "1" {
		var manualList []string
		if manualCardsRaw != "" {
			for _, part := range strings.Split(manualCardsRaw, ",") {
				if p := strings.TrimSpace(part); p != "" {
					manualList = append(manualList, p)
				}
			}
		}
		res, err := divination.Cast(divination.DivinationRequest{
			System:        system,
			Spread:        spread,
			Question:      question,
			Mode:          mode,
			AllowReversed: allowReversed,
			IncludeWyrd:   includeWyrd,
			RuneTradition: runeTradition,
			ManualCards:   manualList,
			Significator:  calcProfileSignificator(activeProfile),
			ProfileID:     profileID,
		})
		if err != nil {
			data.Error = err.Error()
		} else {
			data.Result = &res
			data.Spread = res.Spread
			data.ResultSVG = template.HTML(divination.RenderDivinationSVG(res))
			data.BindruneHTML = template.HTML(res.BindruneSVG)
			data.ResultMD = divination.RenderDivinationMarkdown(res)
			if s.store != nil && activeProfile != nil {
				if _, err := s.store.AddDivination(ownerEmail, activeProfile.ID, res); err == nil {
					if p, ok := s.store.GetProfile(ownerEmail, activeProfile.ID); ok {
						data.ActiveProfile = &p
						data.Profiles = s.store.ListProfiles(ownerEmail)
						data.Stats = computeDivinationStats(&p)
					}
					data.SavedNotice = fmt.Sprintf("Расклад сохранён в профиль «%s».", activeProfile.Name)
				}
			}
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.tmpl.ExecuteTemplate(w, "divination.html", data)
}

func (s *Server) handleDeleteDivination(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.Error(w, "store is not configured", http.StatusServiceUnavailable)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	profileID := r.FormValue("profile_id")
	divID := r.FormValue("div_id")
	if err := s.store.DeleteDivination(s.currentOwnerEmail(r), profileID, divID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/divination?profile_id="+url.QueryEscape(profileID), http.StatusSeeOther)
}

func (s *Server) handleShareDivination(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.Error(w, "store is not configured", http.StatusServiceUnavailable)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	profileID := r.FormValue("profile_id")
	divID := r.FormValue("div_id")
	if _, err := s.store.EnableDivinationShare(s.currentOwnerEmail(r), profileID, divID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/divination?profile_id="+url.QueryEscape(profileID)+"&div_id="+url.QueryEscape(divID), http.StatusSeeOther)
}

func (s *Server) handleUnshareDivination(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.Error(w, "store is not configured", http.StatusServiceUnavailable)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	profileID := r.FormValue("profile_id")
	divID := r.FormValue("div_id")
	if err := s.store.RevokeDivinationShare(s.currentOwnerEmail(r), profileID, divID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/divination?profile_id="+url.QueryEscape(profileID), http.StatusSeeOther)
}

func (s *Server) handlePublicDivinationShare(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.NotFound(w, r)
		return
	}
	token := r.PathValue("token")
	profileName, item, ok := s.store.GetDivinationByShareToken(token)
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.tmpl.ExecuteTemplate(w, "share_divination.html", shareDivinationPageData{
		Version:     version.Version,
		Token:       token,
		ProfileName: profileName,
		Result:      item.Result,
		ResultSVG:   template.HTML(divination.RenderDivinationSVG(item.Result)),
	})
}

func (s *Server) handlePublicDivinationShareSVG(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.NotFound(w, r)
		return
	}
	_, item, ok := s.store.GetDivinationByShareToken(r.PathValue("token"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	svg := divination.RenderDivinationSVG(item.Result)
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="divination-%s.svg"`, item.Result.System))
	_, _ = w.Write([]byte(svg))
}

func (s *Server) handlePublicDivinationShareMD(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.NotFound(w, r)
		return
	}
	_, item, ok := s.store.GetDivinationByShareToken(r.PathValue("token"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	md := divination.RenderDivinationMarkdown(item.Result)
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="divination-%s.md"`, item.Result.System))
	_, _ = w.Write([]byte(md))
}

func (s *Server) handleAPIDivination(w http.ResponseWriter, r *http.Request) {
	var req divination.DivinationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	res, err := divination.Cast(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(res)
}

func (s *Server) handleDivinationNote(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		http.Error(w, "store is not configured", http.StatusServiceUnavailable)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	profileID := r.FormValue("profile_id")
	divID := r.FormValue("div_id")
	note := r.FormValue("note")
	if err := s.store.UpdateDivinationNote(s.currentOwnerEmail(r), profileID, divID, note); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/divination?profile_id="+url.QueryEscape(profileID)+"&div_id="+url.QueryEscape(divID), http.StatusSeeOther)
}

func calcProfileSignificator(p *store.Profile) string {
	if p == nil || strings.TrimSpace(p.Base.DatesRaw) == "" {
		return ""
	}
	firstLine := strings.TrimSpace(strings.Split(p.Base.DatesRaw, "\n")[0])
	if len(firstLine) > 10 {
		firstLine = firstLine[:10]
	}
	t, err := time.Parse("2006-01-02", firstLine)
	if err != nil {
		return ""
	}
	day := t.Day()
	for day > 22 {
		sum := 0
		for day > 0 {
			sum += day % 10
			day /= 10
		}
		day = sum
	}
	arc := astro.LookupArcana(day)
	jd := astro.JulianDay(t.Add(12 * time.Hour))
	lons := astro.ComputeTropicalLongitudes(jd)
	sign := astro.Signs[int(astro.NormalizeDeg(lons["sun"])/30)%12]
	return fmt.Sprintf("Личный Аркан %d «%s» · Солнце: %s %s", arc.Number, arc.Name, sign.Symbol, sign.Name)
}

func computeDivinationStats(p *store.Profile) *divinationProfileStats {
	if p == nil || len(p.Divinations) == 0 {
		return nil
	}
	cardCounts := map[string]int{}
	elemCounts := map[string]int{}
	for _, sd := range p.Divinations {
		for _, it := range sd.Result.Items {
			if it.Name != "" {
				cardCounts[it.Name]++
			}
			if it.Element != "" {
				elemCounts[it.Element]++
			}
		}
	}
	var top []divStatEntry
	for k, v := range cardCounts {
		top = append(top, divStatEntry{Name: k, Count: v})
	}
	sort.Slice(top, func(i, j int) bool {
		if top[i].Count != top[j].Count {
			return top[i].Count > top[j].Count
		}
		return top[i].Name < top[j].Name
	})
	if len(top) > 5 {
		top = top[:5]
	}
	domElem := ""
	maxElem := 0
	for e, c := range elemCounts {
		if c > maxElem {
			maxElem = c
			domElem = e
		}
	}
	return &divinationProfileStats{
		Total:           len(p.Divinations),
		TopCards:        top,
		DominantElement: domElem,
	}
}
