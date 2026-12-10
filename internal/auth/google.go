package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	sessionCookieName = "astro_session"
	stateCookieName   = "astro_oauth_state"
	defaultAuthURL    = "https://accounts.google.com/o/oauth2/v2/auth"
	defaultTokenURL   = "https://oauth2.googleapis.com/token"
	defaultUserURL    = "https://www.googleapis.com/oauth2/v3/userinfo"
)

type contextKey string

const userContextKey contextKey = "auth_user"

// User represents an authenticated Google account stored in the session cookie.
type User struct {
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture,omitempty"`
	Exp     int64  `json:"exp"`
}

// OAuthProvider describes one enabled OAuth2 / OIDC login provider.
type OAuthProvider struct {
	ID           string
	DisplayName  string
	ClientID     string
	ClientSecret string
	RedirectURL  string
	AuthURL      string
	TokenURL     string
	UserInfoURL  string
	EmailURL     string
	Scopes       string
	Prompt       string
}

// Config configures optional multi-provider OAuth2 authentication via environment variables.
type Config struct {
	Enabled       bool
	ClientID      string
	ClientSecret  string
	RedirectURL   string
	SessionSecret []byte
	AllowedEmails map[string]bool
	Providers     []OAuthProvider

	AuthURL     string
	TokenURL    string
	UserInfoURL string
	HTTPClient  *http.Client
}

// LoadConfigFromEnv reads OAuth2 configuration for Google, GitHub, Yandex, and generic OAuth/OIDC.
func LoadConfigFromEnv() (Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("BASE_URL")), "/")
	if baseURL == "" {
		baseURL = fmt.Sprintf("http://localhost:%s", port)
	}

	var providers []OAuthProvider

	// 1. Google OAuth2
	googleExplicit := os.Getenv("GOOGLE_AUTH_ENABLED")
	googleID := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID"))
	googleSecret := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET"))
	if parseBoolEnv(googleExplicit) || (googleExplicit == "" && googleID != "" && googleSecret != "") {
		if googleID == "" || googleSecret == "" {
			return Config{}, errors.New("GOOGLE_AUTH_ENABLED is true, but GOOGLE_CLIENT_ID or GOOGLE_CLIENT_SECRET is empty")
		}
		redir := strings.TrimSpace(os.Getenv("GOOGLE_REDIRECT_URL"))
		if redir == "" {
			redir = baseURL + "/auth/google/callback"
		}
		providers = append(providers, OAuthProvider{
			ID:           "google",
			DisplayName:  "Google",
			ClientID:     googleID,
			ClientSecret: googleSecret,
			RedirectURL:  redir,
			AuthURL:      defaultAuthURL,
			TokenURL:     defaultTokenURL,
			UserInfoURL:  defaultUserURL,
			Scopes:       "openid email profile",
			Prompt:       "select_account",
		})
	}

	// 2. GitHub OAuth2
	githubExplicit := os.Getenv("GITHUB_AUTH_ENABLED")
	githubID := strings.TrimSpace(os.Getenv("GITHUB_CLIENT_ID"))
	githubSecret := strings.TrimSpace(os.Getenv("GITHUB_CLIENT_SECRET"))
	if parseBoolEnv(githubExplicit) || (githubExplicit == "" && githubID != "" && githubSecret != "") {
		if githubID == "" || githubSecret == "" {
			return Config{}, errors.New("GITHUB_AUTH_ENABLED is true, but GITHUB_CLIENT_ID or GITHUB_CLIENT_SECRET is empty")
		}
		redir := strings.TrimSpace(os.Getenv("GITHUB_REDIRECT_URL"))
		if redir == "" {
			redir = baseURL + "/auth/github/callback"
		}
		providers = append(providers, OAuthProvider{
			ID:           "github",
			DisplayName:  "GitHub",
			ClientID:     githubID,
			ClientSecret: githubSecret,
			RedirectURL:  redir,
			AuthURL:      "https://github.com/login/oauth/authorize",
			TokenURL:     "https://github.com/login/oauth/access_token",
			UserInfoURL:  "https://api.github.com/user",
			EmailURL:     "https://api.github.com/user/emails",
			Scopes:       "read:user user:email",
		})
	}

	// 3. Yandex ID OAuth2
	yandexExplicit := os.Getenv("YANDEX_AUTH_ENABLED")
	yandexID := strings.TrimSpace(os.Getenv("YANDEX_CLIENT_ID"))
	yandexSecret := strings.TrimSpace(os.Getenv("YANDEX_CLIENT_SECRET"))
	if parseBoolEnv(yandexExplicit) || (yandexExplicit == "" && yandexID != "" && yandexSecret != "") {
		if yandexID == "" || yandexSecret == "" {
			return Config{}, errors.New("YANDEX_AUTH_ENABLED is true, but YANDEX_CLIENT_ID or YANDEX_CLIENT_SECRET is empty")
		}
		redir := strings.TrimSpace(os.Getenv("YANDEX_REDIRECT_URL"))
		if redir == "" {
			redir = baseURL + "/auth/yandex/callback"
		}
		providers = append(providers, OAuthProvider{
			ID:           "yandex",
			DisplayName:  "Яндекс ID",
			ClientID:     yandexID,
			ClientSecret: yandexSecret,
			RedirectURL:  redir,
			AuthURL:      "https://oauth.yandex.ru/authorize",
			TokenURL:     "https://oauth.yandex.ru/token",
			UserInfoURL:  "https://login.yandex.ru/info?format=json",
		})
	}

	// 4. Generic OAuth2 / OIDC
	oauthExplicit := os.Getenv("OAUTH_AUTH_ENABLED")
	oauthID := strings.TrimSpace(os.Getenv("OAUTH_CLIENT_ID"))
	oauthSecret := strings.TrimSpace(os.Getenv("OAUTH_CLIENT_SECRET"))
	oauthAuthURL := strings.TrimSpace(os.Getenv("OAUTH_AUTH_URL"))
	oauthTokenURL := strings.TrimSpace(os.Getenv("OAUTH_TOKEN_URL"))
	oauthUserURL := strings.TrimSpace(os.Getenv("OAUTH_USERINFO_URL"))
	if parseBoolEnv(oauthExplicit) || (oauthExplicit == "" && oauthID != "" && oauthSecret != "" && oauthAuthURL != "" && oauthTokenURL != "" && oauthUserURL != "") {
		if oauthID == "" || oauthSecret == "" || oauthAuthURL == "" || oauthTokenURL == "" || oauthUserURL == "" {
			return Config{}, errors.New("OAUTH_AUTH_ENABLED is true, but OAUTH_CLIENT_ID/SECRET or OAUTH_*_URL is empty")
		}
		redir := strings.TrimSpace(os.Getenv("OAUTH_REDIRECT_URL"))
		if redir == "" {
			redir = baseURL + "/auth/oauth/callback"
		}
		dispName := strings.TrimSpace(os.Getenv("OAUTH_PROVIDER_NAME"))
		if dispName == "" {
			dispName = "OAuth / OIDC"
		}
		scopes := strings.TrimSpace(os.Getenv("OAUTH_SCOPES"))
		if scopes == "" {
			scopes = "openid email profile"
		}
		providers = append(providers, OAuthProvider{
			ID:           "oauth",
			DisplayName:  dispName,
			ClientID:     oauthID,
			ClientSecret: oauthSecret,
			RedirectURL:  redir,
			AuthURL:      oauthAuthURL,
			TokenURL:     oauthTokenURL,
			UserInfoURL:  oauthUserURL,
			Scopes:       scopes,
		})
	}

	if len(providers) == 0 {
		return Config{Enabled: false}, nil
	}

	secret := []byte(os.Getenv("SESSION_SECRET"))
	if len(secret) == 0 {
		secret = make([]byte, 32)
		if _, err := rand.Read(secret); err != nil {
			return Config{}, fmt.Errorf("generate session secret: %w", err)
		}
	}

	var allowed map[string]bool
	for _, envName := range []string{"GOOGLE_ALLOWED_EMAILS", "AUTH_ALLOWED_EMAILS"} {
		if rawAllowed := strings.TrimSpace(os.Getenv(envName)); rawAllowed != "" {
			if allowed == nil {
				allowed = make(map[string]bool)
			}
			for _, item := range strings.Split(rawAllowed, ",") {
				email := strings.ToLower(strings.TrimSpace(item))
				if email != "" {
					allowed[email] = true
				}
			}
		}
	}

	return Config{
		Enabled:       true,
		ClientID:      googleID,
		ClientSecret:  googleSecret,
		RedirectURL:   baseURL + "/auth/google/callback",
		SessionSecret: secret,
		AllowedEmails: allowed,
		Providers:     providers,
		AuthURL:       defaultAuthURL,
		TokenURL:      defaultTokenURL,
		UserInfoURL:   defaultUserURL,
		HTTPClient:    &http.Client{Timeout: 10 * time.Second},
	}, nil
}

func parseBoolEnv(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// Manager provides HTTP handlers and middleware for multi-provider OAuth2 Auth.
type Manager struct {
	cfg       Config
	providers map[string]OAuthProvider
	order     []OAuthProvider
}

// NewManager creates a Manager from Config, filling default endpoints if unset.
func NewManager(cfg Config) *Manager {
	if cfg.AuthURL == "" {
		cfg.AuthURL = defaultAuthURL
	}
	if cfg.TokenURL == "" {
		cfg.TokenURL = defaultTokenURL
	}
	if cfg.UserInfoURL == "" {
		cfg.UserInfoURL = defaultUserURL
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 10 * time.Second}
	}
	m := &Manager{
		cfg:       cfg,
		providers: make(map[string]OAuthProvider),
	}
	for _, p := range cfg.Providers {
		m.providers[p.ID] = p
		m.order = append(m.order, p)
	}
	// Backward compatibility: if Config was constructed manually with ClientID/ClientSecret
	if len(m.order) == 0 && cfg.Enabled && cfg.ClientID != "" {
		gp := OAuthProvider{
			ID:           "google",
			DisplayName:  "Google",
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			AuthURL:      cfg.AuthURL,
			TokenURL:     cfg.TokenURL,
			UserInfoURL:  cfg.UserInfoURL,
			Scopes:       "openid email profile",
			Prompt:       "select_account",
		}
		m.providers["google"] = gp
		m.order = append(m.order, gp)
	}
	return m
}

// Providers returns the configured OAuth2 providers in display order.
func (m *Manager) Providers() []OAuthProvider {
	if m == nil {
		return nil
	}
	return append([]OAuthProvider(nil), m.order...)
}

// ProviderNames returns the display names of all enabled OAuth2 providers.
func (m *Manager) ProviderNames() []string {
	var names []string
	for _, p := range m.Providers() {
		names = append(names, p.DisplayName)
	}
	return names
}

// RegisterRoutes mounts login, logout, and per-provider OAuth2 start/callback handlers.
func (m *Manager) RegisterRoutes(mux *http.ServeMux) {
	if m == nil || !m.Enabled() {
		return
	}
	mux.HandleFunc("GET /auth/login", m.HandleLogin)
	mux.HandleFunc("GET /auth/logout", m.HandleLogout)
	mux.HandleFunc("POST /auth/logout", m.HandleLogout)
	for _, p := range m.order {
		pid := p.ID
		mux.HandleFunc("GET /auth/"+pid+"/start", m.HandleProviderStart(pid))
		mux.HandleFunc("GET /auth/"+pid+"/callback", m.HandleProviderCallback(pid))
	}
}

// Enabled reports whether Google authentication is active.
func (m *Manager) Enabled() bool {
	return m != nil && m.cfg.Enabled
}

// UserFromContext extracts the authenticated user from request context, if any.
func UserFromContext(ctx context.Context) (*User, bool) {
	u, ok := ctx.Value(userContextKey).(*User)
	return u, ok && u != nil
}

// ContextWithUser returns a context with the given authenticated user attached.
func ContextWithUser(ctx context.Context, u *User) context.Context {
	return context.WithValue(ctx, userContextKey, u)
}

// Middleware enforces authentication on all non-auth routes when Enabled is true.
func (m *Manager) Middleware(next http.Handler) http.Handler {
	if !m.Enabled() {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/healthz" || path == "/guide" || strings.HasPrefix(path, "/auth/") || strings.HasPrefix(path, "/share/") || strings.HasPrefix(path, "/share-div/") {
			next.ServeHTTP(w, r)
			return
		}

		user, err := m.readSession(r)
		if err != nil {
			if strings.HasPrefix(path, "/api/") {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}
			http.Redirect(w, r, "/auth/login", http.StatusFound)
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// HandleLogin renders the OAuth2 Sign-In page with buttons for all enabled providers.
func (m *Manager) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if !m.Enabled() {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	var btns strings.Builder
	for _, p := range m.order {
		icon := "🔐"
		switch p.ID {
		case "google":
			icon = "🔵"
		case "github":
			icon = "🐙"
		case "yandex":
			icon = "🔴"
		}
		btns.WriteString(fmt.Sprintf(`<a class="btn btn-%s" href="/auth/%s/start">%s Войти через %s</a>`,
			html.EscapeString(p.ID), html.EscapeString(p.ID), icon, html.EscapeString(p.DisplayName)))
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="ru">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Вход — Astro Service</title>
  <script>
    (function () {
      try {
        var t = localStorage.getItem('astro_theme') || 'dark';
        document.documentElement.setAttribute('data-theme', t);
      } catch (e) {}
    })();
  </script>
  <style>
    :root { --bg: #020617; --card: #0f172a; --border: #334155; --text: #f8fafc; --muted: #94a3b8; }
    :root[data-theme="light"] { --bg: #f8fafc; --card: #ffffff; --border: #cbd5e1; --text: #0f172a; --muted: #475569; }
    :root[data-theme="classic"] { --bg: #f6efe2; --card: #fffdf7; --border: #d4c4a8; --text: #2c2216; --muted: #6b5842; }
    body { margin: 0; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: var(--bg); color: var(--text); display: grid; place-items: center; min-height: 100vh; }
    .card { background: var(--card); border: 1px solid var(--border); border-radius: 16px; padding: 32px; max-width: 400px; width: 90%%; text-align: center; }
    h1 { margin: 0 0 10px; font-size: 1.4rem; }
    p { margin: 0 0 22px; color: var(--muted); font-size: 0.92rem; }
    .btns { display: grid; gap: 10px; }
    a.btn { display: block; background: linear-gradient(135deg, #38bdf8, #818cf8); color: #020617; text-decoration: none; font-weight: 700; padding: 11px 20px; border-radius: 8px; }
    a.btn-github { background: #24292f; color: #ffffff; border: 1px solid #444c56; }
    a.btn-yandex { background: #fc3f1d; color: #ffffff; }
    a.btn:hover { opacity: 0.92; }
  </style>
</head>
<body>
  <div class="card">
    <h1>Astro Service</h1>
    <p>Для доступа к генератору графиков, таблиц и гаданий выберите способ входа.</p>
    <div class="btns">%s</div>
  </div>
</body>
</html>`, btns.String())
}

// HandleGoogleStart redirects the user to Google's OAuth2 consent screen.
func (m *Manager) HandleGoogleStart(w http.ResponseWriter, r *http.Request) {
	m.HandleProviderStart("google")(w, r)
}

// HandleProviderStart redirects the user to the given OAuth2 provider's consent screen.
func (m *Manager) HandleProviderStart(providerID string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !m.Enabled() {
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}
		p, ok := m.providers[providerID]
		if !ok {
			http.NotFound(w, r)
			return
		}
		state, err := randomToken(24)
		if err != nil {
			http.Error(w, "failed to generate oauth state", http.StatusInternalServerError)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     stateCookieName,
			Value:    state,
			Path:     "/",
			MaxAge:   300,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})

		params := url.Values{}
		params.Set("client_id", p.ClientID)
		params.Set("redirect_uri", p.RedirectURL)
		params.Set("response_type", "code")
		if p.Scopes != "" {
			params.Set("scope", p.Scopes)
		}
		params.Set("state", state)
		if p.Prompt != "" {
			params.Set("prompt", p.Prompt)
		}

		http.Redirect(w, r, p.AuthURL+"?"+params.Encode(), http.StatusFound)
	}
}

// HandleGoogleCallback exchanges the OAuth2 code and creates a signed session cookie.
func (m *Manager) HandleGoogleCallback(w http.ResponseWriter, r *http.Request) {
	m.HandleProviderCallback("google")(w, r)
}

// HandleProviderCallback handles the OAuth2 callback for the specified provider.
func (m *Manager) HandleProviderCallback(providerID string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !m.Enabled() {
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}
		p, ok := m.providers[providerID]
		if !ok {
			http.NotFound(w, r)
			return
		}

		stateCookie, err := r.Cookie(stateCookieName)
		if err != nil || stateCookie.Value == "" || stateCookie.Value != r.URL.Query().Get("state") {
			http.Error(w, "invalid oauth state", http.StatusBadRequest)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: stateCookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true})

		code := r.URL.Query().Get("code")
		if code == "" {
			http.Error(w, "missing authorization code", http.StatusBadRequest)
			return
		}

		accessToken, err := m.exchangeCodeForProvider(r.Context(), p, code)
		if err != nil {
			http.Error(w, "oauth token exchange failed", http.StatusBadGateway)
			return
		}

		user, err := m.fetchUserInfoForProvider(r.Context(), p, accessToken)
		if err != nil {
			http.Error(w, "failed to fetch user profile", http.StatusBadGateway)
			return
		}

		if len(m.cfg.AllowedEmails) > 0 && !m.cfg.AllowedEmails[strings.ToLower(user.Email)] {
			http.Error(w, "access denied for this email", http.StatusForbidden)
			return
		}

		user.Exp = time.Now().Add(24 * time.Hour).Unix()
		token, err := m.signUser(user)
		if err != nil {
			http.Error(w, "failed to create session", http.StatusInternalServerError)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     sessionCookieName,
			Value:    token,
			Path:     "/",
			MaxAge:   86400,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
		http.Redirect(w, r, "/", http.StatusFound)
	}
}

// HandleLogout clears the session cookie and redirects to login.
func (m *Manager) HandleLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	if m.Enabled() {
		http.Redirect(w, r, "/auth/login", http.StatusFound)
		return
	}
	http.Redirect(w, r, "/", http.StatusFound)
}

func (m *Manager) exchangeCodeForProvider(ctx context.Context, p OAuthProvider, code string) (string, error) {
	form := url.Values{}
	form.Set("code", code)
	form.Set("client_id", p.ClientID)
	form.Set("client_secret", p.ClientSecret)
	form.Set("redirect_uri", p.RedirectURL)
	form.Set("grant_type", "authorization_code")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := m.cfg.HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token endpoint status %d", resp.StatusCode)
	}

	var payload struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", err
	}
	if payload.AccessToken == "" {
		return "", errors.New("empty access token")
	}
	return payload.AccessToken, nil
}

func (m *Manager) fetchUserInfoForProvider(ctx context.Context, p OAuthProvider, accessToken string) (User, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.UserInfoURL, nil)
	if err != nil {
		return User{}, err
	}
	switch p.ID {
	case "yandex":
		req.Header.Set("Authorization", "OAuth "+accessToken)
	case "github":
		req.Header.Set("Authorization", "Bearer "+accessToken)
		req.Header.Set("Accept", "application/vnd.github+json")
	default:
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}

	resp, err := m.cfg.HTTPClient.Do(req)
	if err != nil {
		return User{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return User{}, fmt.Errorf("userinfo endpoint status %d", resp.StatusCode)
	}

	switch p.ID {
	case "github":
		var gh struct {
			Login     string `json:"login"`
			Name      string `json:"name"`
			Email     string `json:"email"`
			AvatarURL string `json:"avatar_url"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&gh); err != nil {
			return User{}, err
		}
		email := strings.TrimSpace(gh.Email)
		if email == "" && p.EmailURL != "" {
			email = m.fetchGitHubPrimaryEmail(ctx, p.EmailURL, accessToken)
		}
		if email == "" && gh.Login != "" {
			email = gh.Login + "@users.noreply.github.com"
		}
		if email == "" {
			return User{}, errors.New("missing email in github userinfo")
		}
		name := gh.Name
		if name == "" {
			name = gh.Login
		}
		return User{Email: email, Name: name, Picture: gh.AvatarURL}, nil

	case "yandex":
		var ya struct {
			DefaultEmail string `json:"default_email"`
			RealName     string `json:"real_name"`
			DisplayName  string `json:"display_name"`
			Login        string `json:"login"`
			AvatarID     string `json:"default_avatar_id"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&ya); err != nil {
			return User{}, err
		}
		if ya.DefaultEmail == "" {
			return User{}, errors.New("missing default_email in yandex userinfo")
		}
		name := ya.RealName
		if name == "" {
			name = ya.DisplayName
		}
		if name == "" {
			name = ya.Login
		}
		pic := ""
		if ya.AvatarID != "" {
			pic = fmt.Sprintf("https://avatars.yandex.net/get-yapic/%s/islands-200", ya.AvatarID)
		}
		return User{Email: ya.DefaultEmail, Name: name, Picture: pic}, nil

	default:
		var u User
		if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
			return User{}, err
		}
		if u.Email == "" {
			return User{}, errors.New("missing email in userinfo")
		}
		return u, nil
	}
}

func (m *Manager) fetchGitHubPrimaryEmail(ctx context.Context, emailURL, accessToken string) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, emailURL, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := m.cfg.HTTPClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		return ""
	}
	defer resp.Body.Close()
	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&emails); err != nil {
		return ""
	}
	for _, e := range emails {
		if e.Primary && e.Verified && e.Email != "" {
			return e.Email
		}
	}
	for _, e := range emails {
		if e.Verified && e.Email != "" {
			return e.Email
		}
	}
	return ""
}

func (m *Manager) signUser(u User) (string, error) {
	raw, err := json.Marshal(u)
	if err != nil {
		return "", err
	}
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	sig := m.hmacSign(encoded)
	return encoded + "." + sig, nil
}

func (m *Manager) readSession(r *http.Request) (*User, error) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil || c.Value == "" {
		return nil, errors.New("missing session")
	}
	parts := strings.Split(c.Value, ".")
	if len(parts) != 2 {
		return nil, errors.New("malformed session")
	}
	expectedSig := m.hmacSign(parts[0])
	if !hmac.Equal([]byte(parts[1]), []byte(expectedSig)) {
		return nil, errors.New("invalid session signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, err
	}
	var u User
	if err := json.Unmarshal(raw, &u); err != nil {
		return nil, err
	}
	if time.Now().Unix() > u.Exp {
		return nil, errors.New("session expired")
	}
	return &u, nil
}

func (m *Manager) hmacSign(payload string) string {
	mac := hmac.New(sha256.New, m.cfg.SessionSecret)
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
