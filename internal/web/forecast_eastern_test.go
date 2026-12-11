package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"astro-service/internal/algorithms"
	"astro-service/internal/forecasts"
)

func newEasternTestMux(t *testing.T) http.Handler {
	t.Helper()
	srv, err := NewServer(algorithms.NewRegistry())
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	mux := http.NewServeMux()
	srv.registerEasternForecastRoutes(mux)
	return mux
}

func TestEasternForecastPage_DefaultAndCustom(t *testing.T) {
	h := newEasternTestMux(t)

	// Default GET
	req := httptest.NewRequest(http.MethodGet, "/forecasts/eastern", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"Восточный и нумерологический прогноз",
		"theme-toggle",
		"astro_theme",
		"/forecasts/periodic",
		"/forecasts/eastern",
		"/forecasts/everyday",
		"Персональный год",
		"Летящие звёзды",
		"Ци Мэнь Дунь Цзя",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("rendered HTML missing %q", want)
		}
	}

	// Custom query params
	req2 := httptest.NewRequest(http.MethodGet, "/forecasts/eastern?birth_date=1988-11-03&target_date=2026-12-12&person_name=%D0%98%D0%B2%D0%B0%D0%BD", nil)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 on custom query, got %d", rec2.Code)
	}
	if !strings.Contains(rec2.Body.String(), "1988-11-03") || !strings.Contains(rec2.Body.String(), "2026-12-12") {
		t.Errorf("rendered HTML missing custom dates")
	}

	// Invalid birth_date renders error box
	reqErr := httptest.NewRequest(http.MethodGet, "/forecasts/eastern?birth_date=not-a-date", nil)
	recErr := httptest.NewRecorder()
	h.ServeHTTP(recErr, reqErr)
	if recErr.Code != http.StatusOK {
		t.Fatalf("expected 200 on error page, got %d", recErr.Code)
	}
	if !strings.Contains(recErr.Body.String(), "error-box") {
		t.Errorf("expected error-box on invalid birth_date")
	}
}

func TestAPIEasternForecast(t *testing.T) {
	h := newEasternTestMux(t)

	payload := map[string]any{
		"birth_date":  "1992-07-14 09:30",
		"target_date": "2026-12-12",
		"timezone":    "UTC",
		"person_name": "Анна",
	}
	raw, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/forecasts/eastern", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var out forecasts.EasternNumerologyForecast
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("unmarshal response failed: %v", err)
	}
	if out.Numerology.PersonalYear.Number != 4 {
		t.Errorf("expected PersonalYear 4, got %d", out.Numerology.PersonalYear.Number)
	}
	if out.Eastern.FlyingStars.AnnualCenterStar != 1 {
		t.Errorf("expected AnnualCenterStar 1, got %d", out.Eastern.FlyingStars.AnnualCenterStar)
	}
	if len(out.Eastern.QiMen.HourlyWindows) != 8 {
		t.Errorf("expected 8 hourly windows, got %d", len(out.Eastern.QiMen.HourlyWindows))
	}

	// Bad request: missing birth_date
	reqBad := httptest.NewRequest(http.MethodPost, "/api/forecasts/eastern", strings.NewReader(`{"target_date":"2026-12-12"}`))
	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing birth_date, got %d", recBad.Code)
	}
}
