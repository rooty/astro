package ai

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type mockRoundTripper func(*http.Request) (*http.Response, error)

func (f mockRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestConfiguredFromEnv(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("OPENAI_API_KEY", "")
	if Configured() {
		t.Fatal("expected Configured() == false when both keys empty")
	}

	t.Setenv("GEMINI_API_KEY", "  AIzaTestSecret123456  ")
	if !Configured() {
		t.Fatal("expected Configured() == true when GEMINI_API_KEY set")
	}
	c := NewClientFromEnv()
	if c.GeminiKey != "AIzaTestSecret123456" {
		t.Fatalf("expected trimmed GeminiKey, got %q", c.GeminiKey)
	}
}

func TestSynthesizeUnconfiguredAndNil(t *testing.T) {
	var nilClient *Client
	if _, err := nilClient.Synthesize(context.Background(), "report", ""); err == nil {
		t.Fatal("expected error for nil Client")
	}

	emptyClient := &Client{}
	if _, err := emptyClient.Synthesize(context.Background(), "report", ""); err == nil {
		t.Fatal("expected error for unconfigured Client")
	}
}

func TestSynthesizeGeminiRedactsSecretOnErrors(t *testing.T) {
	const secret = "AIzaSySecretKey_DoNotLeak_987654321"

	t.Run("url.Error transport failure", func(t *testing.T) {
		client := &Client{
			GeminiKey: secret,
			HTTPClient: &http.Client{
				Transport: mockRoundTripper(func(r *http.Request) (*http.Response, error) {
					return nil, &url.Error{
						Op:  "Post",
						URL: r.URL.String(),
						Err: errors.New("dial tcp timeout for key=" + secret),
					}
				}),
			},
		}

		_, err := client.Synthesize(context.Background(), "# Chart", "Вопрос")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("secret leaked in returned error: %q", err.Error())
		}
		if !strings.Contains(err.Error(), "[REDACTED]") {
			t.Fatalf("expected [REDACTED] marker in error, got %q", err.Error())
		}
	})

	t.Run("non-2xx HTTP response", func(t *testing.T) {
		client := &Client{
			GeminiKey: secret,
			HTTPClient: &http.Client{
				Transport: mockRoundTripper(func(r *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusForbidden,
						Body:       io.NopCloser(strings.NewReader(`{"error":{"message":"API key invalid: ` + secret + `"}}`)),
						Header:     make(http.Header),
					}, nil
				}),
			},
		}

		_, err := client.Synthesize(context.Background(), "# Chart", "")
		if err == nil {
			t.Fatal("expected error for HTTP 403, got nil")
		}
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("secret leaked in HTTP error: %q", err.Error())
		}
		if !strings.Contains(err.Error(), "403") || !strings.Contains(err.Error(), "[REDACTED]") {
			t.Fatalf("unexpected HTTP error: %q", err.Error())
		}
	})

	t.Run("success", func(t *testing.T) {
		client := &Client{
			GeminiKey: secret,
			HTTPClient: &http.Client{
				Transport: mockRoundTripper(func(r *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(`{"candidates":[{"content":{"parts":[{"text":"Готовый синтез"}]}}]}`)),
						Header:     make(http.Header),
					}, nil
				}),
			},
		}
		got, err := client.Synthesize(context.Background(), "# Chart", "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "Готовый синтез" {
			t.Fatalf("expected synthesized text, got %q", got)
		}
	})
}

func TestSynthesizeOpenAIErrorsAndSuccess(t *testing.T) {
	const openAISecret = "sk-proj-secret-openai-token-123456"

	t.Run("url.Error redaction", func(t *testing.T) {
		client := &Client{
			OpenAIKey: openAISecret,
			HTTPClient: &http.Client{
				Transport: mockRoundTripper(func(r *http.Request) (*http.Response, error) {
					return nil, &url.Error{
						Op:  "Post",
						URL: r.URL.String(),
						Err: errors.New("auth failed for " + openAISecret),
					}
				}),
			},
		}
		_, err := client.Synthesize(context.Background(), "# Chart", "")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if strings.Contains(err.Error(), openAISecret) || !strings.Contains(err.Error(), "[REDACTED]") {
			t.Fatalf("unexpected error sanitization: %q", err.Error())
		}
	})

	t.Run("non-2xx HTTP response", func(t *testing.T) {
		client := &Client{
			OpenAIKey: openAISecret,
			HTTPClient: &http.Client{
				Transport: mockRoundTripper(func(r *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusUnauthorized,
						Body:       io.NopCloser(strings.NewReader(`{"error":"invalid key ` + openAISecret + `"}`)),
						Header:     make(http.Header),
					}, nil
				}),
			},
		}
		_, err := client.Synthesize(context.Background(), "# Chart", "")
		if err == nil {
			t.Fatal("expected error for HTTP 401, got nil")
		}
		if strings.Contains(err.Error(), openAISecret) || !strings.Contains(err.Error(), "401") {
			t.Fatalf("unexpected error: %q", err.Error())
		}
	})

	t.Run("success", func(t *testing.T) {
		client := &Client{
			OpenAIKey: openAISecret,
			HTTPClient: &http.Client{
				Transport: mockRoundTripper(func(r *http.Request) (*http.Response, error) {
					if r.Header.Get("Authorization") != "Bearer "+openAISecret {
						t.Fatalf("missing Bearer auth header")
					}
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"OpenAI ответ"}}]}`)),
						Header:     make(http.Header),
					}, nil
				}),
			},
		}
		got, err := client.Synthesize(context.Background(), "# Chart", "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "OpenAI ответ" {
			t.Fatalf("expected OpenAI response, got %q", got)
		}
	})
}
