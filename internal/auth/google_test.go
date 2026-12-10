package auth

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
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

func TestMultiProviderOAuthFromEnvAndFlows(t *testing.T) {
	t.Setenv("GOOGLE_AUTH_ENABLED", "false")
	t.Setenv("GITHUB_CLIENT_ID", "gh-id")
	t.Setenv("GITHUB_CLIENT_SECRET", "gh-sec")
	t.Setenv("YANDEX_CLIENT_ID", "ya-id")
	t.Setenv("YANDEX_CLIENT_SECRET", "ya-sec")
	t.Setenv("OAUTH_CLIENT_ID", "oid-id")
	t.Setenv("OAUTH_CLIENT_SECRET", "oid-sec")
	t.Setenv("OAUTH_AUTH_URL", "https://auth.example.com/authorize")
	t.Setenv("OAUTH_TOKEN_URL", "https://auth.example.com/token")
	t.Setenv("OAUTH_USERINFO_URL", "https://auth.example.com/userinfo")
	t.Setenv("OAUTH_PROVIDER_NAME", "Keycloak")
	t.Setenv("AUTH_ALLOWED_EMAILS", "gh@example.com,ya@yandex.ru,oidc@example.com")

	cfg, err := LoadConfigFromEnv()
	if err != nil || !cfg.Enabled || len(cfg.Providers) != 3 {
		t.Fatalf("expected 3 providers enabled, got enabled=%v len=%d err=%v", cfg.Enabled, len(cfg.Providers), err)
	}

	// Override endpoints for mock HTTP testing
	for i := range cfg.Providers {
		switch cfg.Providers[i].ID {
		case "github":
			cfg.Providers[i].TokenURL = "https://mock.local/gh/token"
			cfg.Providers[i].UserInfoURL = "https://mock.local/gh/user"
			cfg.Providers[i].EmailURL = "https://mock.local/gh/emails"
		case "yandex":
			cfg.Providers[i].TokenURL = "https://mock.local/ya/token"
			cfg.Providers[i].UserInfoURL = "https://mock.local/ya/info"
		case "oauth":
			cfg.Providers[i].TokenURL = "https://mock.local/oidc/token"
			cfg.Providers[i].UserInfoURL = "https://mock.local/oidc/userinfo"
		}
	}

	cfg.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			switch r.URL.Path {
			case "/gh/token", "/ya/token", "/oidc/token":
				return &http.Response{
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader(`{"access_token":"tok-123"}`)),
					Header:     make(http.Header),
				}, nil
			case "/gh/user":
				return &http.Response{
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader(`{"login":"octocat","name":"Octo Cat"}`)),
					Header:     make(http.Header),
				}, nil
			case "/gh/emails":
				return &http.Response{
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader(`[{"email":"gh@example.com","primary":true,"verified":true}]`)),
					Header:     make(http.Header),
				}, nil
			case "/ya/info":
				return &http.Response{
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader(`{"default_email":"ya@yandex.ru","real_name":"Иван Иванов"}`)),
					Header:     make(http.Header),
				}, nil
			case "/oidc/userinfo":
				return &http.Response{
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader(`{"email":"oidc@example.com","name":"OIDC User"}`)),
					Header:     make(http.Header),
				}, nil
			default:
				return &http.Response{StatusCode: 404, Body: io.NopCloser(strings.NewReader(""))}, nil
			}
		}),
	}

	mgr := NewManager(cfg)
	mux := http.NewServeMux()
	mgr.RegisterRoutes(mux)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		u, _ := UserFromContext(r.Context())
		_, _ = w.Write([]byte("OK:" + u.Email))
	})
	handler := mgr.Middleware(mux)

	// Login page lists all 3 providers
	recLogin := httptest.NewRecorder()
	handler.ServeHTTP(recLogin, httptest.NewRequest(http.MethodGet, "/auth/login", nil))
	loginHTML := recLogin.Body.String()
	for _, want := range []string{"/auth/github/start", "/auth/yandex/start", "/auth/oauth/start", "Keycloak"} {
		if !strings.Contains(loginHTML, want) {
			t.Fatalf("expected %q on login page", want)
		}
	}

	// Complete start + callback for each provider
	for _, tc := range []struct {
		id, email string
	}{
		{"github", "gh@example.com"},
		{"yandex", "ya@yandex.ru"},
		{"oauth", "oidc@example.com"},
	} {
		recStart := httptest.NewRecorder()
		handler.ServeHTTP(recStart, httptest.NewRequest(http.MethodGet, "/auth/"+tc.id+"/start", nil))
		if recStart.Code != http.StatusFound {
			t.Fatalf("%s start status = %d", tc.id, recStart.Code)
		}
		loc, _ := url.Parse(recStart.Header().Get("Location"))
		state := loc.Query().Get("state")
		var sc *http.Cookie
		for _, c := range recStart.Result().Cookies() {
			if c.Name == stateCookieName {
				sc = c
			}
		}
		cbReq := httptest.NewRequest(http.MethodGet, "/auth/"+tc.id+"/callback?code=c1&state="+url.QueryEscape(state), nil)
		cbReq.AddCookie(sc)
		recCB := httptest.NewRecorder()
		handler.ServeHTTP(recCB, cbReq)
		if recCB.Code != http.StatusFound {
			t.Fatalf("%s callback status = %d: %s", tc.id, recCB.Code, recCB.Body.String())
		}
		var sess *http.Cookie
		for _, c := range recCB.Result().Cookies() {
			if c.Name == sessionCookieName {
				sess = c
			}
		}
		authed := httptest.NewRequest(http.MethodGet, "/", nil)
		authed.AddCookie(sess)
		recOK := httptest.NewRecorder()
		handler.ServeHTTP(recOK, authed)
		if !strings.Contains(recOK.Body.String(), "OK:"+tc.email) {
			t.Fatalf("%s expected OK:%s, got %q", tc.id, tc.email, recOK.Body.String())
		}
	}
}

func TestTelegramLoginWidgetAuth(t *testing.T) {
	t.Setenv("GOOGLE_AUTH_ENABLED", "false")
	t.Setenv("TELEGRAM_AUTH_ENABLED", "true")
	t.Setenv("TELEGRAM_BOT_TOKEN", "123456:TEST_BOT_TOKEN")
	t.Setenv("TELEGRAM_BOT_USERNAME", "wh_radar_bot")
	t.Setenv("TELEGRAM_ALLOWED_IDS", "9128418133,wh_user")

	cfg, err := LoadConfigFromEnv()
	if err != nil || !cfg.Enabled || cfg.TelegramBotUsername != "wh_radar_bot" {
		t.Fatalf("unexpected telegram auth config: %+v err=%v", cfg, err)
	}
	mgr := NewManager(cfg)
	mux := http.NewServeMux()
	mgr.RegisterRoutes(mux)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		u, _ := UserFromContext(r.Context())
		_, _ = w.Write([]byte("TG:" + u.Email + ":" + u.Name))
	})
	handler := mgr.Middleware(mux)

	// Login page embeds Telegram Login Widget script
	recLogin := httptest.NewRecorder()
	handler.ServeHTTP(recLogin, httptest.NewRequest(http.MethodGet, "/auth/login", nil))
	if !strings.Contains(recLogin.Body.String(), `data-telegram-login="wh_radar_bot"`) {
		t.Fatalf("expected telegram widget script on login page")
	}

	signTG := func(vals url.Values, token string) string {
		var pairs []string
		for k, v := range vals {
			pairs = append(pairs, k+"="+v[0])
		}
		sort.Strings(pairs)
		sk := sha256.Sum256([]byte(token))
		mac := hmac.New(sha256.New, sk[:])
		mac.Write([]byte(strings.Join(pairs, "\n")))
		return hex.EncodeToString(mac.Sum(nil))
	}

	nowStr := strconv.FormatInt(time.Now().Unix(), 10)
	q := url.Values{
		"id":         {"9128418133"},
		"first_name": {"Vitaliy"},
		"username":   {"wh_user"},
		"auth_date":  {nowStr},
	}
	q.Set("hash", signTG(q, "123456:TEST_BOT_TOKEN"))

	// Invalid hash rejected with 403
	badQ := url.Values{}
	for k, v := range q {
		badQ[k] = v
	}
	badQ.Set("hash", strings.Repeat("0", 64))
	recBad := httptest.NewRecorder()
	handler.ServeHTTP(recBad, httptest.NewRequest(http.MethodGet, "/auth/telegram/callback?"+badQ.Encode(), nil))
	if recBad.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for bad telegram hash, got %d", recBad.Code)
	}

	// Valid hash succeeds and sets session cookie
	recOK := httptest.NewRecorder()
	handler.ServeHTTP(recOK, httptest.NewRequest(http.MethodGet, "/auth/telegram/callback?"+q.Encode(), nil))
	if recOK.Code != http.StatusFound {
		t.Fatalf("expected 302 on valid telegram callback, got %d: %s", recOK.Code, recOK.Body.String())
	}
	var sess *http.Cookie
	for _, c := range recOK.Result().Cookies() {
		if c.Name == sessionCookieName {
			sess = c
		}
	}
	if sess == nil {
		t.Fatal("expected session cookie after telegram callback")
	}
	authed := httptest.NewRequest(http.MethodGet, "/", nil)
	authed.AddCookie(sess)
	recHome := httptest.NewRecorder()
	handler.ServeHTTP(recHome, authed)
	if !strings.Contains(recHome.Body.String(), "TG:tg:9128418133@telegram.local:Vitaliy") {
		t.Fatalf("unexpected authed body: %q", recHome.Body.String())
	}
}
