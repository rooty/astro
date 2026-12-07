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

// Config configures optional Google OAuth2 authentication via environment variables.
type Config struct {
	Enabled       bool
	ClientID      string
	ClientSecret  string
	RedirectURL   string
	SessionSecret []byte
	AllowedEmails map[string]bool

	AuthURL     string
	TokenURL    string
	UserInfoURL string
	HTTPClient  *http.Client
}

// LoadConfigFromEnv reads Google Auth configuration from environment variables.
// Activation is controlled by GOOGLE_AUTH_ENABLED=true (or 1 / yes).
func LoadConfigFromEnv() (Config, error) {
	enabled := parseBoolEnv(os.Getenv("GOOGLE_AUTH_ENABLED"))
	if !enabled {
		return Config{Enabled: false}, nil
	}

	clientID := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID"))
	clientSecret := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET"))
	if clientID == "" || clientSecret == "" {
		return Config{}, errors.New("GOOGLE_AUTH_ENABLED is true, but GOOGLE_CLIENT_ID or GOOGLE_CLIENT_SECRET is empty")
	}

	redirectURL := strings.TrimSpace(os.Getenv("GOOGLE_REDIRECT_URL"))
	if redirectURL == "" {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		redirectURL = fmt.Sprintf("http://localhost:%s/auth/google/callback", port)
	}

	secret := []byte(os.Getenv("SESSION_SECRET"))
	if len(secret) == 0 {
		secret = make([]byte, 32)
		if _, err := rand.Read(secret); err != nil {
			return Config{}, fmt.Errorf("generate session secret: %w", err)
		}
	}

	var allowed map[string]bool
	if rawAllowed := strings.TrimSpace(os.Getenv("GOOGLE_ALLOWED_EMAILS")); rawAllowed != "" {
		allowed = make(map[string]bool)
		for _, item := range strings.Split(rawAllowed, ",") {
			email := strings.ToLower(strings.TrimSpace(item))
			if email != "" {
				allowed[email] = true
			}
		}
	}

	return Config{
		Enabled:       true,
		ClientID:      clientID,
		ClientSecret:  clientSecret,
		RedirectURL:   redirectURL,
		SessionSecret: secret,
		AllowedEmails: allowed,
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

// Manager provides HTTP handlers and middleware for Google Auth.
type Manager struct {
	cfg Config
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
	return &Manager{cfg: cfg}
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

// HandleLogin renders a simple Google Sign-In page.
func (m *Manager) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if !m.Enabled() {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(`<!DOCTYPE html>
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
    .card { background: var(--card); border: 1px solid var(--border); border-radius: 16px; padding: 32px; max-width: 380px; width: 90%; text-align: center; }
    h1 { margin: 0 0 10px; font-size: 1.4rem; }
    p { margin: 0 0 24px; color: var(--muted); font-size: 0.92rem; }
    a.btn { display: inline-block; background: linear-gradient(135deg, #38bdf8, #818cf8); color: #020617; text-decoration: none; font-weight: 700; padding: 11px 22px; border-radius: 8px; }
    a.btn:hover { opacity: 0.92; }
  </style>
</head>
<body>
  <div class="card">
    <h1>Astro Service</h1>
    <p>Для доступа к генератору графиков и таблиц войдите через Google.</p>
    <a class="btn" href="/auth/google/start">Войти через Google</a>
  </div>
</body>
</html>`))
}

// HandleGoogleStart redirects the user to Google's OAuth2 consent screen.
func (m *Manager) HandleGoogleStart(w http.ResponseWriter, r *http.Request) {
	if !m.Enabled() {
		http.Redirect(w, r, "/", http.StatusFound)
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
	params.Set("client_id", m.cfg.ClientID)
	params.Set("redirect_uri", m.cfg.RedirectURL)
	params.Set("response_type", "code")
	params.Set("scope", "openid email profile")
	params.Set("state", state)
	params.Set("prompt", "select_account")

	http.Redirect(w, r, m.cfg.AuthURL+"?"+params.Encode(), http.StatusFound)
}

// HandleGoogleCallback exchanges the OAuth2 code and creates a signed session cookie.
func (m *Manager) HandleGoogleCallback(w http.ResponseWriter, r *http.Request) {
	if !m.Enabled() {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	stateCookie, err := r.Cookie(stateCookieName)
	if err != nil || stateCookie.Value == "" || stateCookie.Value != r.URL.Query().Get("state") {
		http.Error(w, "invalid oauth state", http.StatusBadRequest)
		return
	}
	// Clear state cookie
	http.SetCookie(w, &http.Cookie{Name: stateCookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true})

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "missing authorization code", http.StatusBadRequest)
		return
	}

	accessToken, err := m.exchangeCode(r.Context(), code)
	if err != nil {
		http.Error(w, "oauth token exchange failed", http.StatusBadGateway)
		return
	}

	user, err := m.fetchUserInfo(r.Context(), accessToken)
	if err != nil {
		http.Error(w, "failed to fetch google user profile", http.StatusBadGateway)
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

func (m *Manager) exchangeCode(ctx context.Context, code string) (string, error) {
	form := url.Values{}
	form.Set("code", code)
	form.Set("client_id", m.cfg.ClientID)
	form.Set("client_secret", m.cfg.ClientSecret)
	form.Set("redirect_uri", m.cfg.RedirectURL)
	form.Set("grant_type", "authorization_code")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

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

func (m *Manager) fetchUserInfo(ctx context.Context, accessToken string) (User, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.cfg.UserInfoURL, nil)
	if err != nil {
		return User{}, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := m.cfg.HTTPClient.Do(req)
	if err != nil {
		return User{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return User{}, fmt.Errorf("userinfo endpoint status %d", resp.StatusCode)
	}

	var u User
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
		return User{}, err
	}
	if u.Email == "" {
		return User{}, errors.New("missing email in userinfo")
	}
	return u, nil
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
