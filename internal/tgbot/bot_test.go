package tgbot

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestHandleUpdateCommands(t *testing.T) {
	bot := &Bot{Token: "test-token"}
	cmds := []string{
		"/start",
		"/help",
		"/tarot Новый проект?",
		"/rune Дорога",
		"/iching Выбор пути",
		"/dice Событие дня",
		"/lenormand Новости",
		"/sky",
		"/retro",
		"/transit 1990-05-15",
	}
	for _, cmd := range cmds {
		reply := bot.HandleUpdate(Update{
			UpdateID: 1,
			Message:  &Message{MessageID: 10, Chat: Chat{ID: 42}, Text: cmd},
		})
		if strings.TrimSpace(reply) == "" {
			t.Fatalf("empty reply for command %q", cmd)
		}
	}
}

func TestPollOnceWithMockTransport(t *testing.T) {
	var sentText string
	var sentURL string

	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if strings.Contains(r.URL.Path, "getUpdates") {
				return &http.Response{
					StatusCode: 200,
					Body: io.NopCloser(strings.NewReader(`{
						"ok": true,
						"result": [
							{"update_id": 100, "message": {"message_id": 1, "chat": {"id": 777}, "text": "/tarot Что ждёт?"}}
						]
					}`)),
					Header: make(http.Header),
				}, nil
			}
			if strings.Contains(r.URL.Path, "sendMessage") {
				sentURL = r.URL.String()
				raw, _ := io.ReadAll(r.Body)
				sentText = string(raw)
				return &http.Response{
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader(`{"ok": true}`)),
					Header:     make(http.Header),
				}, nil
			}
			return &http.Response{StatusCode: 404, Body: io.NopCloser(strings.NewReader(""))}, nil
		}),
	}

	bot := &Bot{
		Token:      "abc123",
		BaseURL:    "https://api.telegram.org",
		HTTPClient: client,
	}
	nextOffset, err := bot.PollOnce(context.Background(), 0)
	if err != nil {
		t.Fatalf("PollOnce failed: %v", err)
	}
	if nextOffset != 101 {
		t.Fatalf("expected offset 101, got %d", nextOffset)
	}
	if !strings.Contains(sentURL, "sendMessage") || !strings.Contains(sentText, "777") {
		t.Fatalf("expected sendMessage payload to chat 777, got url=%s body=%s", sentURL, sentText)
	}

	// CheckStatus should call getMe and retain lastChatID=777 from PollOnce
	client2 := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if strings.Contains(r.URL.Path, "getMe") {
				return &http.Response{
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader(`{"ok":true,"result":{"id":99,"username":"astro_test_bot","first_name":"AstroBot"}}`)),
					Header:     make(http.Header),
				}, nil
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true}`)), Header: make(http.Header)}, nil
		}),
	}
	bot.HTTPClient = client2
	st := bot.CheckStatus(context.Background())
	if !st.Enabled || !st.Connected || st.Username != "astro_test_bot" || st.LastChatID != 777 {
		t.Fatalf("unexpected BotStatus: %+v", st)
	}
	if err := bot.SendTestMessage(context.Background(), 777, ""); err != nil {
		t.Fatalf("SendTestMessage failed: %v", err)
	}
}

func TestTokenRedactedOnTransportErrors(t *testing.T) {
	const secretToken = "123456789:AAFakeSecretTelegramTokenXYZ"

	bot := &Bot{
		Token:   secretToken,
		BaseURL: "https://api.telegram.org",
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				return nil, &url.Error{
					Op:  r.Method,
					URL: r.URL.String(),
					Err: errors.New("dial tcp 149.154.167.220:443: i/o timeout token=" + secretToken),
				}
			}),
		},
	}

	// 1. SendMessage
	err := bot.SendMessage(context.Background(), 777, "привет")
	if err == nil {
		t.Fatal("SendMessage: expected error, got nil")
	}
	if strings.Contains(err.Error(), secretToken) || !strings.Contains(err.Error(), "[REDACTED]") {
		t.Fatalf("SendMessage error leaked or missed redaction: %q", err.Error())
	}

	// 2. PollOnce
	nextOffset, pollErr := bot.PollOnce(context.Background(), 42)
	if pollErr == nil {
		t.Fatal("PollOnce: expected error, got nil")
	}
	if nextOffset != 42 {
		t.Fatalf("PollOnce: expected offset 42 preserved, got %d", nextOffset)
	}
	if strings.Contains(pollErr.Error(), secretToken) || !strings.Contains(pollErr.Error(), "[REDACTED]") {
		t.Fatalf("PollOnce error leaked or missed redaction: %q", pollErr.Error())
	}
	bot.mu.RLock()
	storedErr := bot.lastError
	bot.mu.RUnlock()
	if storedErr == "" || strings.Contains(storedErr, secretToken) || !strings.Contains(storedErr, "[REDACTED]") {
		t.Fatalf("bot.lastError leaked or missed redaction: %q", storedErr)
	}

	// 3. CheckStatus
	st := bot.CheckStatus(context.Background())
	if st.Connected {
		t.Fatal("CheckStatus: expected Connected=false on transport error")
	}
	if st.LastError == "" || strings.Contains(st.LastError, secretToken) || !strings.Contains(st.LastError, "[REDACTED]") {
		t.Fatalf("BotStatus.LastError leaked or missed redaction: %q", st.LastError)
	}
}

func TestPollOnceErrorsPreserveOffsetAndLastError(t *testing.T) {
	const secretToken = "987654321:AAAnotherSecretToken"

	cases := []struct {
		name       string
		statusCode int
		body       string
		wantSubstr string
	}{
		{
			name:       "http_401_unauthorized",
			statusCode: http.StatusUnauthorized,
			body:       `{"ok":false,"description":"Unauthorized"}`,
			wantSubstr: "401",
		},
		{
			name:       "http_429_too_many_requests",
			statusCode: http.StatusTooManyRequests,
			body:       `{"ok":false,"description":"Too Many Requests: retry after 5"}`,
			wantSubstr: "429",
		},
		{
			name:       "http_200_ok_false_conflict",
			statusCode: http.StatusOK,
			body:       `{"ok":false,"description":"Conflict: terminated by other getUpdates request"}`,
			wantSubstr: "Conflict",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bot := &Bot{
				Token:     secretToken,
				BaseURL:   "https://api.telegram.org",
				lastError: "previous error",
				HTTPClient: &http.Client{
					Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
						return &http.Response{
							StatusCode: tc.statusCode,
							Body:       io.NopCloser(strings.NewReader(tc.body)),
							Header:     make(http.Header),
						}, nil
					}),
				},
			}

			nextOffset, err := bot.PollOnce(context.Background(), 55)
			if err == nil {
				t.Fatalf("%s: expected error, got nil", tc.name)
			}
			if nextOffset != 55 {
				t.Fatalf("%s: expected offset 55 preserved, got %d", tc.name, nextOffset)
			}
			if !strings.Contains(err.Error(), tc.wantSubstr) {
				t.Fatalf("%s: expected %q in error %q", tc.name, tc.wantSubstr, err.Error())
			}
			if strings.Contains(err.Error(), secretToken) {
				t.Fatalf("%s: secret token leaked in error %q", tc.name, err.Error())
			}

			bot.mu.RLock()
			lastErr := bot.lastError
			bot.mu.RUnlock()
			if lastErr == "" || !strings.Contains(lastErr, tc.wantSubstr) {
				t.Fatalf("%s: expected lastError preserved/updated, got %q", tc.name, lastErr)
			}
		})
	}
}
