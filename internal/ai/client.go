package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Client performs optional AI synthesis using GEMINI_API_KEY or OPENAI_API_KEY.
type Client struct {
	GeminiKey  string
	OpenAIKey  string
	HTTPClient *http.Client
}

// NewClientFromEnv builds an AI client from environment variables.
func NewClientFromEnv() *Client {
	return &Client{
		GeminiKey:  strings.TrimSpace(os.Getenv("GEMINI_API_KEY")),
		OpenAIKey:  strings.TrimSpace(os.Getenv("OPENAI_API_KEY")),
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// Configured returns true if either GEMINI_API_KEY or OPENAI_API_KEY is set.
func Configured() bool {
	return strings.TrimSpace(os.Getenv("GEMINI_API_KEY")) != "" ||
		strings.TrimSpace(os.Getenv("OPENAI_API_KEY")) != ""
}

// Synthesize asks the configured LLM to synthesize a Russian reading from reportMD.
func (c *Client) Synthesize(ctx context.Context, reportMD, question string) (string, error) {
	if c == nil {
		return "", errors.New("AI client is nil")
	}
	prompt := "Ты опытный астролог и аналитик. Сделай структурированный, практичный и бережный синтез на русском языке по данным расчёта ниже."
	if strings.TrimSpace(question) != "" {
		prompt += "\nЗапрос пользователя: " + strings.TrimSpace(question)
	}
	prompt += "\n\nДанные расчёта:\n" + reportMD

	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}

	if c.GeminiKey != "" {
		return callGemini(ctx, httpClient, c.GeminiKey, prompt)
	}
	if c.OpenAIKey != "" {
		return callOpenAI(ctx, httpClient, c.OpenAIKey, prompt)
	}
	return "", errors.New("AI-синтез не настроен: задайте GEMINI_API_KEY или OPENAI_API_KEY в .env")
}

func redactSecret(s, secret string) string {
	if secret == "" || s == "" {
		return s
	}
	return strings.ReplaceAll(s, secret, "[REDACTED]")
}

func sanitizeAPIKeyError(err error, apiKey string) error {
	if err == nil || apiKey == "" {
		return err
	}
	if ue, ok := err.(*url.Error); ok {
		return &url.Error{
			Op:  ue.Op,
			URL: redactSecret(ue.URL, apiKey),
			Err: sanitizeAPIKeyError(ue.Err, apiKey),
		}
	}
	var ue *url.Error
	if errors.As(err, &ue) {
		ue.URL = redactSecret(ue.URL, apiKey)
	}
	if strings.Contains(err.Error(), apiKey) {
		return errors.New(redactSecret(err.Error(), apiKey))
	}
	return err
}

func callGemini(ctx context.Context, client *http.Client, apiKey, prompt string) (string, error) {
	bodyBytes, _ := json.Marshal(map[string]any{
		"contents": []map[string]any{
			{"parts": []map[string]string{{"text": prompt}}},
		},
	})
	endpoint := "https://generativelanguage.googleapis.com/v1beta/models/gemini-2.5-flash:generateContent?key=" + apiKey
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", sanitizeAPIKeyError(err, apiKey)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "", sanitizeAPIKeyError(err, apiKey)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("gemini error %d: %s", resp.StatusCode, redactSecret(string(raw), apiKey))
	}
	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", sanitizeAPIKeyError(err, apiKey)
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("empty response from Gemini")
	}
	return parsed.Candidates[0].Content.Parts[0].Text, nil
}

func callOpenAI(ctx context.Context, client *http.Client, apiKey, prompt string) (string, error) {
	bodyBytes, _ := json.Marshal(map[string]any{
		"model": "gpt-4o-mini",
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.openai.com/v1/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", sanitizeAPIKeyError(err, apiKey)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)
	resp, err := client.Do(req)
	if err != nil {
		return "", sanitizeAPIKeyError(err, apiKey)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("openai error %d: %s", resp.StatusCode, redactSecret(string(raw), apiKey))
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", sanitizeAPIKeyError(err, apiKey)
	}
	if len(parsed.Choices) == 0 {
		return "", errors.New("empty response from OpenAI")
	}
	return parsed.Choices[0].Message.Content, nil
}
