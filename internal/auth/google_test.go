package auth

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestLoadConfigFromEnv(t *testing.T) {
	t.Setenv("GOOGLE_AUTH_ENABLED", "")
	cfg, err := LoadConfigFromEnv()
	if err != nil || cfg.Enabled {
		t.Fatalf("expected disabled auth by default, got enabled=%v err=%v", cfg.Enabled, err)
	}

	t.Setenv("GOOGLE_AUTH_ENABLED", "true")
	t.Setenv("GOOGLE_CLIENT_ID", "")
	t.Setenv("GOOGLE_CLIENT_SECRET", "")
	if _, err := LoadConfigFromEnv(); err == nil {
		t.Fatal("expected error when GOOGLE_AUTH_ENABLED=true without credentials")
	}

	t.Setenv("GOOGLE_CLIENT_ID", "cid")
	t.Setenv("GOOGLE_CLIENT_SECRET", "csecret")
	t.Setenv("GOOGLE_ALLOWED_EMAILS", "Alice@example.com, bob@example.com")
	cfg, err = LoadConfigFromEnv()
	if err != nil || !cfg.Enabled {
		t.Fatalf("expected enabled auth, got err=%v", err)
	}
	if !cfg.AllowedEmails["alice@example.com"] || !cfg.AllowedEmails["bob@example.com"] {
		t.Fatalf("unexpected allowed emails map: %+v", cfg.AllowedEmails)
	}
}

func TestGoogleOAuthFlowAndMiddleware(t *testing.T) {
	mockClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			switch r.URL.Path {
			case "/token":
				body, _ := json.Marshal(map[string]string{"access_token": "mock-token"})
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(bytes.NewReader(body)),
				}, nil
			case "/userinfo":
				if r.Header.Get("Authorization") != "Bearer mock-token" {
					return &http.Response{
						StatusCode: http.StatusUnauthorized,
						Body:       io.NopCloser(strings.NewReader("bad token")),
					}, nil
				}
				body, _ := json.Marshal(User{Email: "user@example.com", Name: "Test User"})
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(bytes.NewReader(body)),
				}, nil
			default:
				return &http.Response{
					StatusCode: http.StatusNotFound,
					Body:       io.NopCloser(strings.NewReader("not found")),
				}, nil
			}
		}),
	}

	mgr := NewManager(Config{
		Enabled:       true,
		ClientID:      "cid",
		ClientSecret:  "csecret",
		RedirectURL:   "http://localhost:8080/auth/google/callback",
		SessionSecret: []byte("test-secret-key-12345"),
		AuthURL:       "https://mock.google/auth",
		TokenURL:      "https://mock.google/token",
		UserInfoURL:   "https://mock.google/userinfo",
		HTTPClient:    mockClient,
	})

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		u, ok := UserFromContext(r.Context())
		if !ok {
			http.Error(w, "no user", http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte("hello " + u.Email))
	})
	mux.HandleFunc("GET /api/cities", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("[]"))
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /auth/login", mgr.HandleLogin)
	mux.HandleFunc("GET /auth/google/start", mgr.HandleGoogleStart)
	mux.HandleFunc("GET /auth/google/callback", mgr.HandleGoogleCallback)
	mux.HandleFunc("GET /auth/logout", mgr.HandleLogout)

	handler := mgr.Middleware(mux)

	// 1. Unauthenticated / redirects to /auth/login
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/auth/login" {
		t.Fatalf("expected redirect to /auth/login, got %d %s", rec.Code, rec.Header().Get("Location"))
	}

	// 2. Unauthenticated /api/* returns 401
	recAPI := httptest.NewRecorder()
	handler.ServeHTTP(recAPI, httptest.NewRequest(http.MethodGet, "/api/cities", nil))
	if recAPI.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on /api/cities, got %d", recAPI.Code)
	}

	// 3. /healthz is open
	recHealth := httptest.NewRecorder()
	handler.ServeHTTP(recHealth, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if recHealth.Code != http.StatusOK {
		t.Fatalf("expected 200 on /healthz, got %d", recHealth.Code)
	}

	// 4. Start OAuth flow
	recStart := httptest.NewRecorder()
	handler.ServeHTTP(recStart, httptest.NewRequest(http.MethodGet, "/auth/google/start", nil))
	if recStart.Code != http.StatusFound {
		t.Fatalf("expected 302 on /auth/google/start, got %d", recStart.Code)
	}
	loc, err := url.Parse(recStart.Header().Get("Location"))
	if err != nil {
		t.Fatalf("invalid redirect url: %v", err)
	}
	state := loc.Query().Get("state")
	var stateCookie *http.Cookie
	for _, c := range recStart.Result().Cookies() {
		if c.Name == stateCookieName {
			stateCookie = c
		}
	}
	if state == "" || stateCookie == nil {
		t.Fatal("missing oauth state or state cookie")
	}

	// 5. Callback exchanges code and sets session cookie
	cbReq := httptest.NewRequest(http.MethodGet, "/auth/google/callback?code=abc&state="+url.QueryEscape(state), nil)
	cbReq.AddCookie(stateCookie)
	recCB := httptest.NewRecorder()
	handler.ServeHTTP(recCB, cbReq)
	if recCB.Code != http.StatusFound || recCB.Header().Get("Location") != "/" {
		t.Fatalf("expected redirect to /, got %d %s", recCB.Code, recCB.Header().Get("Location"))
	}
	var sessCookie *http.Cookie
	for _, c := range recCB.Result().Cookies() {
		if c.Name == sessionCookieName {
			sessCookie = c
		}
	}
	if sessCookie == nil || sessCookie.Value == "" {
		t.Fatal("expected session cookie after callback")
	}

	// 6. Authenticated request to / succeeds
	authedReq := httptest.NewRequest(http.MethodGet, "/", nil)
	authedReq.AddCookie(sessCookie)
	recAuthed := httptest.NewRecorder()
	handler.ServeHTTP(recAuthed, authedReq)
	if recAuthed.Code != http.StatusOK || !strings.Contains(recAuthed.Body.String(), "user@example.com") {
		t.Fatalf("expected authenticated response, got %d %s", recAuthed.Code, recAuthed.Body.String())
	}

	// 7. Logout clears cookie
	recLogout := httptest.NewRecorder()
	handler.ServeHTTP(recLogout, httptest.NewRequest(http.MethodGet, "/auth/logout", nil))
	if recLogout.Code != http.StatusFound || recLogout.Header().Get("Location") != "/auth/login" {
		t.Fatalf("expected redirect to /auth/login on logout, got %d", recLogout.Code)
	}
}
