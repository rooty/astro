package tgbot

import (
	"context"
	"io"
	"net/http"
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
