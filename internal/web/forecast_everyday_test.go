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

func newTestEverydayMux(t *testing.T) http.Handler {
	t.Helper()
	srv, err := NewServer(algorithms.NewRegistry())
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	mux := http.NewServeMux()
	srv.registerEverydayForecastRoutes(mux)
	return mux
}

func TestEverydayForecastPage_SSR(t *testing.T) {
	mux := newTestEverydayMux(t)

	req := httptest.NewRequest(http.MethodGet, "/forecasts/everyday?date=2026-05-10&system=runes&mode=daily", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{
		"Повседневные прогнозы и оракулы",
		"2026-05-10",
		"theme-toggle",
		"astro_theme",
		"/forecasts/periodic",
		"/forecasts/eastern",
		"/forecasts/everyday",
		"Лунный календарь",
		"Карта дня",
		"Сонник",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("expected rendered HTML to contain %q", want)
		}
	}
}

func TestAPIEverydayForecast(t *testing.T) {
	mux := newTestEverydayMux(t)

	payload := `{"date":"2026-05-10","card_system":"tarot","card_mode":"daily"}`
	req := httptest.NewRequest(http.MethodPost, "/api/forecasts/everyday", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}
	var out forecasts.EverydayForecast
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode JSON failed: %v", err)
	}
	if out.Date != "2026-05-10" || len(out.LunarMonth.Days) != 31 || out.CardOfDay.Card.Name == "" {
		t.Fatalf("unexpected everyday forecast response: %+v", out)
	}

	// Bad date
	reqBad := httptest.NewRequest(http.MethodPost, "/api/forecasts/everyday", bytes.NewBufferString(`{"date":"not-a-date"}`))
	recBad := httptest.NewRecorder()
	mux.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad date, got %d", recBad.Code)
	}

	// Bad system
	reqBadSys := httptest.NewRequest(http.MethodPost, "/api/forecasts/everyday", bytes.NewBufferString(`{"card_system":"invalid"}`))
	recBadSys := httptest.NewRecorder()
	mux.ServeHTTP(recBadSys, reqBadSys)
	if recBadSys.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad card_system, got %d", recBadSys.Code)
	}
}

func TestAPIDreamInterpret(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("OPENAI_API_KEY", "")
	mux := newTestEverydayMux(t)

	payload := `{"text":"Мне снилось море и летящая белая птица","mood":"спокойный","date":"2026-05-10"}`
	req := httptest.NewRequest(http.MethodPost, "/api/forecasts/dream", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}
	var out forecasts.DreamResult
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode JSON failed: %v", err)
	}
	if len(out.MatchedSymbols) < 2 || out.DeterministicSummary == "" || out.MoonContext == "" {
		t.Fatalf("unexpected dream result: %+v", out)
	}

	// Empty text -> 400
	reqEmpty := httptest.NewRequest(http.MethodPost, "/api/forecasts/dream", bytes.NewBufferString(`{"text":"  "}`))
	recEmpty := httptest.NewRecorder()
	mux.ServeHTTP(recEmpty, reqEmpty)
	if recEmpty.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty dream text, got %d", recEmpty.Code)
	}
}
