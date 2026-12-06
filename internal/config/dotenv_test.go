package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotEnvMissingFile(t *testing.T) {
	if err := LoadDotEnv(filepath.Join(t.TempDir(), "missing.env")); err != nil {
		t.Fatalf("expected nil for missing .env, got %v", err)
	}
}

func TestLoadDotEnvParsesAndRespectsExisting(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	content := `# Comment line
PORT=9090
export GOOGLE_AUTH_ENABLED="true"
GOOGLE_CLIENT_ID='my-client-id'
GOOGLE_ALLOWED_EMAILS=a@b.com,c@d.com # inline comment
EXISTING_VAR=from_file
`
	if err := os.WriteFile(envPath, []byte(content), 0600); err != nil {
		t.Fatalf("write temp .env: %v", err)
	}

	t.Setenv("EXISTING_VAR", "from_os")
	// Ensure test keys are unset before loading and cleaned up after
	for _, k := range []string{"PORT", "GOOGLE_AUTH_ENABLED", "GOOGLE_CLIENT_ID", "GOOGLE_ALLOWED_EMAILS"} {
		k := k
		if prev, ok := os.LookupEnv(k); ok {
			t.Cleanup(func() { _ = os.Setenv(k, prev) })
		} else {
			t.Cleanup(func() { _ = os.Unsetenv(k) })
		}
		_ = os.Unsetenv(k)
	}

	if err := LoadDotEnv(envPath); err != nil {
		t.Fatalf("LoadDotEnv failed: %v", err)
	}

	checks := map[string]string{
		"PORT":                  "9090",
		"GOOGLE_AUTH_ENABLED":   "true",
		"GOOGLE_CLIENT_ID":      "my-client-id",
		"GOOGLE_ALLOWED_EMAILS": "a@b.com,c@d.com",
		"EXISTING_VAR":          "from_os",
	}
	for k, want := range checks {
		if got := os.Getenv(k); got != want {
			t.Fatalf("env %s: expected %q, got %q", k, want, got)
		}
	}
}
