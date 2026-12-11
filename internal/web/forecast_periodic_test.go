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

func TestPeriodicForecastPage(t *testing.T) {
	reg := algorithms.NewRegistry()
	srv, err := NewServer(reg)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	mux := http.NewServeMux()
	srv.registerPeriodicForecastRoutes(mux)

	// 1. Default GET renders full SSR page with theme toggle and nav links
	req := httptest.NewRequest(http.MethodGet, "/forecasts/periodic", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"Периодические прогнозы",
		"theme-toggle",
		"astro_theme",
		"/forecasts/periodic",
		"/forecasts/eastern",
		"/forecasts/everyday",
		"</html>",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("rendered HTML missing %q", want)
		}
	}

	// 2. Explicit birth_date and target_date
	req2 := httptest.NewRequest(http.MethodGet, "/forecasts/periodic?birth_date=1992-07-14+09:30&target_date=2026-04-15&tab=biorhythms", nil)
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec2.Code)
	}
	body2 := rec2.Body.String()
	if !strings.Contains(body2, "2026-04-15") || !strings.Contains(body2, "Соляр 2026 года") {
		t.Fatal("rendered HTML missing expected target_date or solar return year")
	}

	// 3. Invalid birth_date renders error box gracefully
	reqErr := httptest.NewRequest(http.MethodGet, "/forecasts/periodic?birth_date=invalid-date", nil)
	recErr := httptest.NewRecorder()
	mux.ServeHTTP(recErr, reqErr)
	if recErr.Code != http.StatusOK {
		t.Fatalf("expected 200 on form error page, got %d", recErr.Code)
	}
	if !strings.Contains(recErr.Body.String(), "error-box") {
		t.Fatal("expected error-box for invalid birth_date")
	}
}

func TestAPIPeriodicForecast(t *testing.T) {
	reg := algorithms.NewRegistry()
	srv, err := NewServer(reg)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	mux := http.NewServeMux()
	srv.registerPeriodicForecastRoutes(mux)

	payload := map[string]any{
		"birth_date":  "1992-07-14 09:30",
		"target_date": "2026-04-15",
		"tz":          "UTC",
		"lat":         55.7558,
		"lon":         37.6173,
	}
	raw, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/forecasts/periodic", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var rep forecasts.PeriodicReport
	if err := json.Unmarshal(rec.Body.Bytes(), &rep); err != nil {
		t.Fatalf("decode JSON failed: %v", err)
	}
	if rep.Daily.Date != "2026-04-15" {
		t.Fatalf("expected daily date 2026-04-15, got %s", rep.Daily.Date)
	}
	if len(rep.Weekly.Days) != 7 {
		t.Fatalf("expected 7 weekly days, got %d", len(rep.Weekly.Days))
	}
	if len(rep.Monthly.Weeks) != 4 {
		t.Fatalf("expected 4 monthly weeks, got %d", len(rep.Monthly.Weeks))
	}
	if rep.SolarReturn.Year != 2026 || rep.SolarReturn.Ascendant == "" {
		t.Fatalf("expected solar return 2026 with ascendant, got %+v", rep.SolarReturn)
	}
	if len(rep.Biorhythms.Cycles) != 4 || len(rep.Biorhythms.Trend) != 7 {
		t.Fatalf("unexpected biorhythms payload: %+v", rep.Biorhythms)
	}

	// Missing birth_date -> 400
	badReq := httptest.NewRequest(http.MethodPost, "/api/forecasts/periodic", strings.NewReader(`{"target_date":"2026-04-15"}`))
	badRec := httptest.NewRecorder()
	mux.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing birth_date, got %d", badRec.Code)
	}
}
