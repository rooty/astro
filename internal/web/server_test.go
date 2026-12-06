package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"astro-service/internal/algorithms"
	"astro-service/internal/store"
)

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

	// 2. Export SVG
	reqSVG := httptest.NewRequest(http.MethodGet, "/export/svg?date=1992-07-14+09:30&algo=harmonic_5&kind=balance", nil)
	recSVG := httptest.NewRecorder()
	handler.ServeHTTP(recSVG, reqSVG)
	if recSVG.Code != http.StatusOK || !strings.Contains(recSVG.Header().Get("Content-Type"), "image/svg+xml") {
		t.Fatalf("unexpected SVG export response: %d %s", recSVG.Code, recSVG.Header().Get("Content-Type"))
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
