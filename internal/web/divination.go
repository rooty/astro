package web

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strings"

	"astro-service/internal/auth"
	"astro-service/internal/divination"
	"astro-service/internal/store"
	"astro-service/internal/version"
)

type divinationPageData struct {
	Version       string
	User          *auth.User
	Profiles      []store.Profile
	ActiveProfile *store.Profile
	System        string
	Spread        string
	Question      string
	Mode          string
	AllowReversed bool
	IncludeWyrd   bool
	SpreadsJSON   template.JS
	Result        *divination.DivinationResult
	ResultSVG     template.HTML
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
		System:        system,
		Spread:        spread,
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
				data.ResultMD = divination.RenderDivinationMarkdown(resCopy)
				data.RevealAll = true
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_ = s.tmpl.ExecuteTemplate(w, "divination.html", data)
				return
			}
		}
	}

	if r.Method == http.MethodPost || r.URL.Query().Get("run") == "1" {
		res, err := divination.Cast(divination.DivinationRequest{
			System:        system,
			Spread:        spread,
			Question:      question,
			Mode:          mode,
			AllowReversed: allowReversed,
			IncludeWyrd:   includeWyrd,
			ProfileID:     profileID,
		})
		if err != nil {
			data.Error = err.Error()
		} else {
			data.Result = &res
			data.Spread = res.Spread
			data.ResultSVG = template.HTML(divination.RenderDivinationSVG(res))
			data.ResultMD = divination.RenderDivinationMarkdown(res)
			if s.store != nil && activeProfile != nil {
				if _, err := s.store.AddDivination(ownerEmail, activeProfile.ID, res); err == nil {
					if p, ok := s.store.GetProfile(ownerEmail, activeProfile.ID); ok {
						data.ActiveProfile = &p
						data.Profiles = s.store.ListProfiles(ownerEmail)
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
