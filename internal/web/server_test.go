package web

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"astro-service/internal/algorithms"
	"astro-service/internal/auth"
	"astro-service/internal/domain"
	"astro-service/internal/store"
	"astro-service/internal/tgbot"
)

func TestIndexRendersWithAuthenticatedUser(t *testing.T) {
	reg := algorithms.NewRegistry()
	srv, err := NewServer(reg)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	// Verify template renders full page when User is present in context
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	ctx := auth.ContextWithUser(req.Context(), &auth.User{Email: "user@example.com", Name: "Vitalii"})
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req.WithContext(ctx))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Vitalii") || !strings.Contains(body, "</html>") || !strings.Contains(body, "<svg") {
		t.Fatal("page truncated or missing full HTML/SVG when authenticated user is present")
	}
}

func TestWebRoutes(t *testing.T) {
	reg := algorithms.NewRegistry()
	srv, err := NewServer(reg)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	handler := srv.Routes()

	// 1. Index page with multiple dates & sidereal algorithm
	req := httptest.NewRequest(http.MethodGet, "/?dates=1992-07-14+09:30%0A1988-11-03&algo=sidereal_lahiri", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /, got %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "sidereal_lahiri") || !strings.Contains(body, "1992-07-14") || !strings.Contains(body, "1988-11-03") {
		t.Fatal("rendered HTML missing expected dates or algorithm")
	}
	if !strings.Contains(body, "<svg") {
		t.Fatal("rendered HTML missing inline SVG")
	}

	// 2. Export SVG (balance, aspect_grid, biwheel)
	reqSVG := httptest.NewRequest(http.MethodGet, "/export/svg?date=1992-07-14+09:30&algo=harmonic_5&kind=balance", nil)
	recSVG := httptest.NewRecorder()
	handler.ServeHTTP(recSVG, reqSVG)
	if recSVG.Code != http.StatusOK || !strings.Contains(recSVG.Header().Get("Content-Type"), "image/svg+xml") {
		t.Fatalf("unexpected SVG export response: %d %s", recSVG.Code, recSVG.Header().Get("Content-Type"))
	}

	reqGrid := httptest.NewRequest(http.MethodGet, "/export/svg?date=1992-07-14+09:30&algo=tropical_equal&kind=aspect_grid", nil)
	recGrid := httptest.NewRecorder()
	handler.ServeHTTP(recGrid, reqGrid)
	if recGrid.Code != http.StatusOK || !strings.Contains(recGrid.Body.String(), "aspect-grid-svg") {
		t.Fatalf("unexpected aspect_grid SVG export: %d", recGrid.Code)
	}

	reqBi := httptest.NewRequest(http.MethodGet, "/export/svg?date=1992-07-14+09:30&event_date=2026-12-07&algo=transit&kind=biwheel", nil)
	recBi := httptest.NewRecorder()
	handler.ServeHTTP(recBi, reqBi)
	if recBi.Code != http.StatusOK || !strings.Contains(recBi.Body.String(), "biwheel-svg") {
		t.Fatalf("unexpected biwheel SVG export: %d", recBi.Code)
	}

	reqMat := httptest.NewRequest(http.MethodGet, "/export/svg?date=1992-07-14&algo=destiny_matrix&kind=destiny_matrix", nil)
	recMat := httptest.NewRecorder()
	handler.ServeHTTP(recMat, reqMat)
	if recMat.Code != http.StatusOK || !strings.Contains(recMat.Body.String(), "matrix-svg") {
		t.Fatalf("unexpected destiny_matrix SVG export: %d", recMat.Code)
	}

	// 3. Export CSV
	reqCSV := httptest.NewRequest(http.MethodGet, "/export/csv?date=1992-07-14&algo=tropical_equal&kind=positions", nil)
	recCSV := httptest.NewRecorder()
	handler.ServeHTTP(recCSV, reqCSV)
	if recCSV.Code != http.StatusOK || !strings.Contains(recCSV.Body.String(), "Солнце") {
		t.Fatalf("unexpected CSV export response: %d", recCSV.Code)
	}

	// 4. JSON API
	payload := `{"dates":["1992-07-14 09:30","2000-01-01"],"algorithm":"harmonic_5"}`
	reqAPI := httptest.NewRequest(http.MethodPost, "/api/generate", bytes.NewBufferString(payload))
	recAPI := httptest.NewRecorder()
	handler.ServeHTTP(recAPI, reqAPI)
	if recAPI.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/generate, got %d: %s", recAPI.Code, recAPI.Body.String())
	}
	var apiResp map[string]any
	if err := json.Unmarshal(recAPI.Body.Bytes(), &apiResp); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}
	results, ok := apiResp["results"].([]any)
	if !ok || len(results) != 2 {
		t.Fatalf("expected 2 results in API response, got %v", apiResp["results"])
	}

	// 5. Cities search API
	reqCities := httptest.NewRequest(http.MethodGet, "/api/cities?q=Санкт", nil)
	recCities := httptest.NewRecorder()
	handler.ServeHTTP(recCities, reqCities)
	if recCities.Code != http.StatusOK || !strings.Contains(recCities.Body.String(), "Санкт-Петербург") {
		t.Fatalf("unexpected /api/cities response: %d %s", recCities.Code, recCities.Body.String())
	}

	// 5b. Guide page
	reqGuide := httptest.NewRequest(http.MethodGet, "/guide", nil)
	recGuide := httptest.NewRecorder()
	handler.ServeHTTP(recGuide, reqGuide)
	if recGuide.Code != http.StatusOK || !strings.Contains(recGuide.Body.String(), "tropical_placidus") ||
		!strings.Contains(recGuide.Body.String(), "biwheel-svg") || !strings.Contains(recGuide.Body.String(), "aspect-grid-svg") ||
		!strings.Contains(recGuide.Body.String(), "matrix-svg") {
		t.Fatalf("unexpected /guide response: %d", recGuide.Code)
	}

	// 6. Unknown algorithm returns 400
	reqBad := httptest.NewRequest(http.MethodGet, "/?algo=nonexistent", nil)
	recBad := httptest.NewRecorder()
	handler.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown algorithm, got %d", recBad.Code)
	}
}

func TestProfilePersistenceFlow(t *testing.T) {
	reg := algorithms.NewRegistry()
	srv, err := NewServer(reg)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	st, err := store.NewStore(filepath.Join(t.TempDir(), "astro.json"))
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	srv.SetStore(st)
	handler := srv.Routes()

	// 1. Create a profile via POST /profiles
	form := url.Values{"name": {"Мария"}}
	reqCreate := httptest.NewRequest(http.MethodPost, "/profiles", strings.NewReader(form.Encode()))
	reqCreate.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recCreate := httptest.NewRecorder()
	handler.ServeHTTP(recCreate, reqCreate)
	if recCreate.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 on POST /profiles, got %d", recCreate.Code)
	}
	loc := recCreate.Header().Get("Location")
	u, _ := url.Parse(loc)
	profileID := u.Query().Get("profile_id")
	if profileID == "" {
		t.Fatalf("expected profile_id in redirect, got %s", loc)
	}

	// 2. Generate and auto-save two calculations for Мария
	reqGen := httptest.NewRequest(http.MethodGet, "/?profile_id="+profileID+"&dates=1992-07-14+09:30%0A1988-11-03&algo=avestan_globa&city=Москва", nil)
	recGen := httptest.NewRecorder()
	handler.ServeHTTP(recGen, reqGen)
	if recGen.Code != http.StatusOK || !strings.Contains(recGen.Body.String(), "Сохранено расчётов") {
		t.Fatalf("expected saved notice, got %d", recGen.Code)
	}

	prof, ok := st.GetProfile("", profileID)
	if !ok || len(prof.Calculations) != 2 {
		t.Fatalf("expected 2 saved calculations, got %+v", prof.Calculations)
	}

	// 3. Open saved calculation by calc_id
	calcID := prof.Calculations[0].ID
	reqOpen := httptest.NewRequest(http.MethodGet, "/?profile_id="+profileID+"&calc_id="+calcID, nil)
	recOpen := httptest.NewRecorder()
	handler.ServeHTTP(recOpen, reqOpen)
	if recOpen.Code != http.StatusOK || !strings.Contains(recOpen.Body.String(), "avestan_globa") {
		t.Fatalf("expected saved calculation view, got %d", recOpen.Code)
	}

	// 4. Delete one calculation
	delForm := url.Values{"profile_id": {profileID}, "calc_id": {calcID}}
	reqDel := httptest.NewRequest(http.MethodPost, "/calculations/delete", strings.NewReader(delForm.Encode()))
	reqDel.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recDel := httptest.NewRecorder()
	handler.ServeHTTP(recDel, reqDel)
	if recDel.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 on delete, got %d", recDel.Code)
	}
	prof, _ = st.GetProfile("", profileID)
	if len(prof.Calculations) != 1 {
		t.Fatalf("expected 1 calculation remaining, got %d", len(prof.Calculations))
	}
}

func TestTimezoneConversion(t *testing.T) {
	reg := algorithms.NewRegistry()
	srv, err := NewServer(reg)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	handler := srv.Routes()

	// July 1992 in Europe/Moscow had summer time (+04:00), so 09:30 -> 05:30 UTC
	req := httptest.NewRequest(http.MethodGet, "/?dates=1992-07-14+09:30&tz=Europe/Moscow", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "05:30") || !strings.Contains(body, "Europe/Moscow") {
		t.Fatalf("expected 05:30 UTC conversion for Europe/Moscow in July 1992")
	}

	// Fixed offset UTC+3: 12:00 -> 09:00 UTC
	reqFixed := httptest.NewRequest(http.MethodGet, "/?dates=2000-01-01+12:00&tz=UTC%2B3", nil)
	recFixed := httptest.NewRecorder()
	handler.ServeHTTP(recFixed, reqFixed)
	if recFixed.Code != http.StatusOK || !strings.Contains(recFixed.Body.String(), "09:00") {
		t.Fatalf("expected 09:00 UTC conversion for UTC+3, got %d", recFixed.Code)
	}
}

func TestPublicShareLinkWithAuthEnabled(t *testing.T) {
	reg := algorithms.NewRegistry()
	authMgr := auth.NewManager(auth.Config{
		Enabled:       true,
		ClientID:      "cid",
		ClientSecret:  "csec",
		SessionSecret: []byte("secret-key"),
	})
	srv, err := NewServer(reg, authMgr)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	st, err := store.NewStore(filepath.Join(t.TempDir(), "astro.json"))
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	srv.SetStore(st)

	prof, err := st.CreateProfile("owner@example.com", "Анна")
	if err != nil {
		t.Fatalf("CreateProfile failed: %v", err)
	}
	alg, _ := reg.Get("avestan_globa")
	res, err := alg.Calculate(domain.BirthInput{
		Date:    time.Date(1995, 3, 21, 10, 0, 0, 0, time.UTC),
		HasTime: true,
	})
	if err != nil {
		t.Fatalf("Calculate failed: %v", err)
	}
	calc, err := st.AddCalculation("owner@example.com", prof.ID, "Москва", res)
	if err != nil {
		t.Fatalf("AddCalculation failed: %v", err)
	}
	token, err := st.EnableShare("owner@example.com", prof.ID, calc.ID)
	if err != nil || token == "" {
		t.Fatalf("EnableShare failed: %v", err)
	}

	handler := srv.Routes()

	// Unauthenticated request to / redirects to /auth/login
	recRoot := httptest.NewRecorder()
	handler.ServeHTTP(recRoot, httptest.NewRequest(http.MethodGet, "/", nil))
	if recRoot.Code != http.StatusFound {
		t.Fatalf("expected 302 on / without auth, got %d", recRoot.Code)
	}

	// Unauthenticated request to /share/{token} succeeds!
	recShare := httptest.NewRecorder()
	handler.ServeHTTP(recShare, httptest.NewRequest(http.MethodGet, "/share/"+token, nil))
	if recShare.Code != http.StatusOK || !strings.Contains(recShare.Body.String(), "Анна") || !strings.Contains(recShare.Body.String(), "<svg") {
		t.Fatalf("expected 200 public share page, got %d", recShare.Code)
	}

	// Unauthenticated request to /share/{token}/svg and /csv also succeed
	recSVG := httptest.NewRecorder()
	handler.ServeHTTP(recSVG, httptest.NewRequest(http.MethodGet, "/share/"+token+"/svg?kind=wheel", nil))
	if recSVG.Code != http.StatusOK || !strings.Contains(recSVG.Body.String(), "<svg") {
		t.Fatalf("expected 200 public share SVG, got %d", recSVG.Code)
	}

	recCSV := httptest.NewRecorder()
	handler.ServeHTTP(recCSV, httptest.NewRequest(http.MethodGet, "/share/"+token+"/csv?kind=positions", nil))
	if recCSV.Code != http.StatusOK || !strings.Contains(recCSV.Body.String(), "Солнце") {
		t.Fatalf("expected 200 public share CSV, got %d", recCSV.Code)
	}

	// Revoking share makes /share/{token} return 404
	if err := st.RevokeShare("owner@example.com", prof.ID, calc.ID); err != nil {
		t.Fatalf("RevokeShare failed: %v", err)
	}
	recRevoked := httptest.NewRecorder()
	handler.ServeHTTP(recRevoked, httptest.NewRequest(http.MethodGet, "/share/"+token, nil))
	if recRevoked.Code != http.StatusNotFound {
		t.Fatalf("expected 404 after RevokeShare, got %d", recRevoked.Code)
	}
}

func TestProfileBaseSeparateAndAlgorithmSwitch(t *testing.T) {
	reg := algorithms.NewRegistry()
	srv, err := NewServer(reg)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	st, err := store.NewStore(filepath.Join(t.TempDir(), "astro.json"))
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	srv.SetStore(st)
	handler := srv.Routes()

	prof, err := st.CreateProfile("", "Виталий")
	if err != nil {
		t.Fatalf("CreateProfile failed: %v", err)
	}

	// Save user base via POST /profiles/base
	baseForm := url.Values{
		"profile_id": {prof.ID},
		"dates":      {"1985-04-12 14:20"},
		"city":       {"Берлин"},
		"tz":         {"Europe/Berlin"},
		"lat":        {"52.5200"},
		"lon":        {"13.4050"},
	}
	reqBase := httptest.NewRequest(http.MethodPost, "/profiles/base", strings.NewReader(baseForm.Encode()))
	reqBase.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recBase := httptest.NewRecorder()
	handler.ServeHTTP(recBase, reqBase)
	if recBase.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 on POST /profiles/base, got %d", recBase.Code)
	}

	// Run algorithm using only profile_id + algo + run=1 (no dates/coords in query)
	reqRun := httptest.NewRequest(http.MethodGet, "/?profile_id="+prof.ID+"&algo=formula_dushi&run=1", nil)
	recRun := httptest.NewRecorder()
	handler.ServeHTTP(recRun, reqRun)
	if recRun.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recRun.Code)
	}
	body := recRun.Body.String()
	if !strings.Contains(body, "1985-04-12 14:20") || !strings.Contains(body, "Берлин") || !strings.Contains(body, "formula_dushi") {
		t.Fatal("expected calculation to use saved profile base and selected algorithm")
	}

	updated, _ := st.GetProfile("", prof.ID)
	if len(updated.Calculations) != 1 || updated.Calculations[0].City != "Берлин" {
		t.Fatalf("expected 1 saved calculation for Берлин, got %+v", updated.Calculations)
	}

	// Run predictive algorithm (transit) and verify both Birth and Event charts are rendered
	reqTransit := httptest.NewRequest(http.MethodGet, "/?profile_id="+prof.ID+"&algo=transit&event_date=2026-12-07&run=1", nil)
	recTransit := httptest.NewRecorder()
	handler.ServeHTTP(recTransit, reqTransit)
	if recTransit.Code != http.StatusOK {
		t.Fatalf("expected 200 on transit, got %d", recTransit.Code)
	}
	tbody := recTransit.Body.String()
	if !strings.Contains(tbody, "Карта на дату рождения") || !strings.Contains(tbody, "Карта на момент события") {
		t.Fatal("expected both birth chart and event chart to be rendered for transit")
	}
}

func TestDivinationRoutesAndPublicShare(t *testing.T) {
	reg := algorithms.NewRegistry()
	srv, err := NewServer(reg)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	st, err := store.NewStore(filepath.Join(t.TempDir(), "astro.json"))
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	srv.SetStore(st)
	handler := srv.Routes()

	prof, err := st.CreateProfile("owner@example.com", "Виталий")
	if err != nil {
		t.Fatalf("CreateProfile failed: %v", err)
	}

	// POST /divination saves reading to profile
	form := url.Values{
		"profile_id":     {prof.ID},
		"system":         {"tarot"},
		"spread":         {"triplet_time"},
		"question":       {"Тестовый вопрос"},
		"mode":           {"daily"},
		"allow_reversed": {"1"},
	}
	reqDiv := httptest.NewRequest(http.MethodPost, "/divination", strings.NewReader(form.Encode()))
	reqDiv.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctx := auth.ContextWithUser(reqDiv.Context(), &auth.User{Email: "owner@example.com", Name: "Vitalii"})
	recDiv := httptest.NewRecorder()
	handler.ServeHTTP(recDiv, reqDiv.WithContext(ctx))
	if recDiv.Code != http.StatusOK || !strings.Contains(recDiv.Body.String(), "divination-svg") {
		t.Fatalf("expected 200 and divination-svg on POST /divination, got %d", recDiv.Code)
	}

	updated, _ := st.GetProfile("owner@example.com", prof.ID)
	if len(updated.Divinations) != 1 {
		t.Fatalf("expected 1 saved divination, got %d", len(updated.Divinations))
	}
	tok, err := st.EnableDivinationShare("owner@example.com", prof.ID, updated.Divinations[0].ID)
	if err != nil || tok == "" {
		t.Fatalf("EnableDivinationShare failed: %v", err)
	}

	// JSON API /api/divination
	reqAPI := httptest.NewRequest(http.MethodPost, "/api/divination", bytes.NewBufferString(`{"system":"runes","spread":"norns","include_wyrd":true}`))
	recAPI := httptest.NewRecorder()
	handler.ServeHTTP(recAPI, reqAPI)
	if recAPI.Code != http.StatusOK || !strings.Contains(recAPI.Body.String(), `"system":"runes"`) {
		t.Fatalf("expected 200 on /api/divination, got %d: %s", recAPI.Code, recAPI.Body.String())
	}

	// Public /share-div/{token}, /svg, /md succeed even when Google Auth is enabled!
	authMgr := auth.NewManager(auth.Config{
		Enabled:       true,
		ClientID:      "cid",
		ClientSecret:  "csec",
		SessionSecret: []byte("secret-key"),
	})
	authSrv, err := NewServer(reg, authMgr)
	if err != nil {
		t.Fatalf("NewServer(auth) failed: %v", err)
	}
	authSrv.SetStore(st)
	authHandler := authSrv.Routes()

	recPub := httptest.NewRecorder()
	authHandler.ServeHTTP(recPub, httptest.NewRequest(http.MethodGet, "/share-div/"+tok, nil))
	if recPub.Code != http.StatusOK || !strings.Contains(recPub.Body.String(), "divination-svg") {
		t.Fatalf("expected 200 on /share-div/%s, got %d", tok, recPub.Code)
	}
	recPubSVG := httptest.NewRecorder()
	authHandler.ServeHTTP(recPubSVG, httptest.NewRequest(http.MethodGet, "/share-div/"+tok+"/svg", nil))
	if recPubSVG.Code != http.StatusOK || !strings.Contains(recPubSVG.Body.String(), "<svg") {
		t.Fatalf("expected 200 on /share-div/%s/svg, got %d", tok, recPubSVG.Code)
	}
	recPubMD := httptest.NewRecorder()
	authHandler.ServeHTTP(recPubMD, httptest.NewRequest(http.MethodGet, "/share-div/"+tok+"/md", nil))
	if recPubMD.Code != http.StatusOK || !strings.Contains(recPubMD.Body.String(), "# Гадание:") {
		t.Fatalf("expected 200 on /share-div/%s/md, got %d", tok, recPubMD.Code)
	}
}

func TestCalendarICSAndAIEndpoints(t *testing.T) {
	reg := algorithms.NewRegistry()
	srv, err := NewServer(reg)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	handler := srv.Routes()

	recCal := httptest.NewRecorder()
	handler.ServeHTTP(recCal, httptest.NewRequest(http.MethodGet, "/calendar?year=2026&month=12&goal=business", nil))
	if recCal.Code != http.StatusOK || !strings.Contains(recCal.Body.String(), "Декабрь 2026") {
		t.Fatalf("expected 200 on /calendar, got %d", recCal.Code)
	}

	recICS := httptest.NewRecorder()
	handler.ServeHTTP(recICS, httptest.NewRequest(http.MethodGet, "/calendar/ics?year=2026&month=12&goal=business", nil))
	if recICS.Code != http.StatusOK || !strings.Contains(recICS.Body.String(), "BEGIN:VCALENDAR") {
		t.Fatalf("expected 200 and VCALENDAR on /calendar/ics, got %d", recICS.Code)
	}

	// AI endpoint returns 503 with clear JSON error when no API key is set in env
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("OPENAI_API_KEY", "")
	reqAI := httptest.NewRequest(http.MethodPost, "/api/ai/interpret", bytes.NewBufferString(`{"report_md":"# Test"}`))
	recAI := httptest.NewRecorder()
	handler.ServeHTTP(recAI, reqAI)
	if recAI.Code != http.StatusServiceUnavailable || !strings.Contains(recAI.Body.String(), "GEMINI_API_KEY") {
		t.Fatalf("expected 503 when AI keys unset, got %d: %s", recAI.Code, recAI.Body.String())
	}
}

func TestPublicShowcasesAndDivinationNote(t *testing.T) {
	reg := algorithms.NewRegistry()
	srv, err := NewServer(reg)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	st, err := store.NewStore(filepath.Join(t.TempDir(), "astro.json"))
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	srv.SetStore(st)
	handler := srv.Routes()

	for _, path := range []string{"/sky", "/retrograde?year=2026", "/horoscope?period=weekly", "/catalog"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for %s, got %d", path, rec.Code)
		}
	}

	prof, _ := st.CreateProfile("", "Тестер")
	form := url.Values{
		"profile_id": {prof.ID},
		"system":     {"lenormand"},
		"spread":     {"len_3"},
		"question":   {"Тест заметки"},
	}
	reqDiv := httptest.NewRequest(http.MethodPost, "/divination", strings.NewReader(form.Encode()))
	reqDiv.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recDiv := httptest.NewRecorder()
	handler.ServeHTTP(recDiv, reqDiv)
	if recDiv.Code != http.StatusOK {
		t.Fatalf("expected 200 on /divination, got %d", recDiv.Code)
	}
	updated, _ := st.GetProfile("", prof.ID)
	if len(updated.Divinations) != 1 {
		t.Fatalf("expected 1 saved divination, got %d", len(updated.Divinations))
	}
	divID := updated.Divinations[0].ID

	noteForm := url.Values{
		"profile_id": {prof.ID},
		"div_id":     {divID},
		"note":       {"Сбылось точно в срок!"},
	}
	reqNote := httptest.NewRequest(http.MethodPost, "/divination/note", strings.NewReader(noteForm.Encode()))
	reqNote.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recNote := httptest.NewRecorder()
	handler.ServeHTTP(recNote, reqNote)
	if recNote.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 on /divination/note, got %d", recNote.Code)
	}
	afterNote, _ := st.GetProfile("", prof.ID)
	if afterNote.Divinations[0].Note != "Сбылось точно в срок!" {
		t.Fatalf("expected saved note, got %q", afterNote.Divinations[0].Note)
	}
}

type tgMockTransport func(*http.Request) (*http.Response, error)

func (f tgMockTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTelegramStatusAndTestMessage(t *testing.T) {
	reg := algorithms.NewRegistry()
	srv, err := NewServer(reg)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	sent := false
	srv.SetTelegramBot(&tgbot.Bot{
		Token:   "tok",
		BaseURL: "https://api.telegram.org",
		HTTPClient: &http.Client{
			Transport: tgMockTransport(func(r *http.Request) (*http.Response, error) {
				if strings.Contains(r.URL.Path, "getMe") {
					return &http.Response{
						StatusCode: 200,
						Body:       io.NopCloser(strings.NewReader(`{"ok":true,"result":{"id":555,"username":"astro_bot","first_name":"Astro"}}`)),
						Header:     make(http.Header),
					}, nil
				}
				if strings.Contains(r.URL.Path, "sendMessage") {
					sent = true
					return &http.Response{
						StatusCode: 200,
						Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
						Header:     make(http.Header),
					}, nil
				}
				return &http.Response{StatusCode: 404, Body: io.NopCloser(strings.NewReader(""))}, nil
			}),
		},
	})
	handler := srv.Routes()

	recGet := httptest.NewRecorder()
	handler.ServeHTTP(recGet, httptest.NewRequest(http.MethodGet, "/telegram", nil))
	if recGet.Code != http.StatusOK || !strings.Contains(recGet.Body.String(), "astro_bot") {
		t.Fatalf("expected /telegram 200 with @astro_bot, got %d", recGet.Code)
	}

	recAPI := httptest.NewRecorder()
	handler.ServeHTTP(recAPI, httptest.NewRequest(http.MethodGet, "/api/telegram/status", nil))
	if recAPI.Code != http.StatusOK || !strings.Contains(recAPI.Body.String(), `"connected":true`) {
		t.Fatalf("expected connected:true on /api/telegram/status, got %d: %s", recAPI.Code, recAPI.Body.String())
	}

	form := url.Values{"chat_id": {"12345"}, "message": {"Привет из теста"}}
	reqPost := httptest.NewRequest(http.MethodPost, "/telegram/test", strings.NewReader(form.Encode()))
	reqPost.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recPost := httptest.NewRecorder()
	handler.ServeHTTP(recPost, reqPost)
	if recPost.Code != http.StatusOK || !sent || !strings.Contains(recPost.Body.String(), "успешно отправлено") {
		t.Fatalf("expected test message sent, got code=%d sent=%v", recPost.Code, sent)
	}
}

func TestInvalidCoordinatesRejectedAcrossEndpoints(t *testing.T) {
	reg := algorithms.NewRegistry()
	srv, err := NewServer(reg)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	st, err := store.NewStore(filepath.Join(t.TempDir(), "astro.json"))
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	srv.SetStore(st)
	handler := srv.Routes()

	prof, err := st.CreateProfile("", "Координатный Тест", store.ProfileBase{
		DatesRaw: "1992-07-14 09:30",
		City:     "Москва",
		Timezone: "Europe/Moscow",
		Lat:      55.7558,
		Lon:      37.6173,
	})
	if err != nil {
		t.Fatalf("CreateProfile failed: %v", err)
	}

	badCoords := []struct {
		name string
		lat  string
		lon  string
	}{
		{name: "NaN_lat", lat: "NaN", lon: "37.6173"},
		{name: "Inf_lat", lat: "Inf", lon: "37.6173"},
		{name: "NegInf_lat", lat: "-Inf", lon: "37.6173"},
		{name: "OOR_lat", lat: "91", lon: "37.6173"},
		{name: "NaN_lon", lat: "55.7558", lon: "NaN"},
		{name: "Inf_lon", lat: "55.7558", lon: "Inf"},
		{name: "NegInf_lon", lat: "55.7558", lon: "-Inf"},
		{name: "OOR_lon", lat: "55.7558", lon: "-181"},
	}

	for _, tc := range badCoords {
		t.Run(tc.name, func(t *testing.T) {
			// 1. GET /
			q := url.Values{
				"dates": {"1992-07-14 09:30"},
				"lat":   {tc.lat},
				"lon":   {tc.lon},
			}
			recIdx := httptest.NewRecorder()
			handler.ServeHTTP(recIdx, httptest.NewRequest(http.MethodGet, "/?"+q.Encode(), nil))
			if recIdx.Code != http.StatusBadRequest {
				t.Fatalf("GET / (%s): expected 400, got %d", tc.name, recIdx.Code)
			}

			// 2. POST /profiles
			createForm := url.Values{
				"name": {"ПлохиеКоординаты"},
				"lat":  {tc.lat},
				"lon":  {tc.lon},
			}
			reqCreate := httptest.NewRequest(http.MethodPost, "/profiles", strings.NewReader(createForm.Encode()))
			reqCreate.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			recCreate := httptest.NewRecorder()
			handler.ServeHTTP(recCreate, reqCreate)
			if recCreate.Code != http.StatusBadRequest {
				t.Fatalf("POST /profiles (%s): expected 400, got %d", tc.name, recCreate.Code)
			}

			// 3. POST /profiles/base
			baseForm := url.Values{
				"profile_id": {prof.ID},
				"dates":      {"1992-07-14 09:30"},
				"city":       {"Москва"},
				"tz":         {"Europe/Moscow"},
				"lat":        {tc.lat},
				"lon":        {tc.lon},
			}
			reqBase := httptest.NewRequest(http.MethodPost, "/profiles/base", strings.NewReader(baseForm.Encode()))
			reqBase.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			recBase := httptest.NewRecorder()
			handler.ServeHTTP(recBase, reqBase)
			if recBase.Code != http.StatusBadRequest {
				t.Fatalf("POST /profiles/base (%s): expected 400, got %d", tc.name, recBase.Code)
			}

			// 4. GET /export/svg
			expQ := url.Values{
				"date": {"1992-07-14 09:30"},
				"algo": {"tropical_equal"},
				"kind": {"wheel"},
				"lat":  {tc.lat},
				"lon":  {tc.lon},
			}
			recSVG := httptest.NewRecorder()
			handler.ServeHTTP(recSVG, httptest.NewRequest(http.MethodGet, "/export/svg?"+expQ.Encode(), nil))
			if recSVG.Code != http.StatusBadRequest {
				t.Fatalf("GET /export/svg (%s): expected 400, got %d", tc.name, recSVG.Code)
			}
		})
	}

	// 5. POST /api/generate with out-of-range and non-finite coordinates
	for _, body := range []string{
		`{"dates":["1992-07-14 09:30"],"latitude":91,"longitude":37.6173}`,
		`{"dates":["1992-07-14 09:30"],"latitude":55.7558,"longitude":-181}`,
		`{"dates":["1992-07-14 09:30"],"latitude":NaN,"longitude":37.6173}`,
		`{"dates":["1992-07-14 09:30"],"latitude":55.7558,"longitude":Inf}`,
	} {
		reqAPI := httptest.NewRequest(http.MethodPost, "/api/generate", strings.NewReader(body))
		recAPI := httptest.NewRecorder()
		handler.ServeHTTP(recAPI, reqAPI)
		if recAPI.Code != http.StatusBadRequest {
			t.Fatalf("POST /api/generate (%s): expected 400, got %d: %s", body, recAPI.Code, recAPI.Body.String())
		}
	}

	// 6. Store is not poisoned: existing profile base is intact, GET /api/profiles and POST /api/profiles work
	gotProf, ok := st.GetProfile("", prof.ID)
	if !ok || gotProf.Base.Lat != 55.7558 || gotProf.Base.Lon != 37.6173 {
		t.Fatalf("existing profile base mutated unexpectedly: %+v", gotProf.Base)
	}
	if all := st.ListProfiles(""); len(all) != 1 {
		t.Fatalf("expected only 1 profile in store after rejected creates, got %d", len(all))
	}

	recList := httptest.NewRecorder()
	handler.ServeHTTP(recList, httptest.NewRequest(http.MethodGet, "/api/profiles", nil))
	if recList.Code != http.StatusOK || !strings.Contains(recList.Body.String(), prof.ID) {
		t.Fatalf("GET /api/profiles failed after bad coordinate requests: %d %s", recList.Code, recList.Body.String())
	}

	reqNew := httptest.NewRequest(http.MethodPost, "/api/profiles", strings.NewReader(`{"name":"Валидный Профиль"}`))
	recNew := httptest.NewRecorder()
	handler.ServeHTTP(recNew, reqNew)
	if recNew.Code != http.StatusCreated || !strings.Contains(recNew.Body.String(), "Валидный Профиль") {
		t.Fatalf("POST /api/profiles failed after bad coordinate requests: %d %s", recNew.Code, recNew.Body.String())
	}
}
