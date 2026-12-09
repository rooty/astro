package tgbot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"astro-service/internal/astro"
	"astro-service/internal/calendar"
	"astro-service/internal/divination"
)

// Bot implements a zero-dependency Telegram Bot API long-polling client.
type Bot struct {
	Token      string
	BaseURL    string
	HTTPClient *http.Client

	mu         sync.RWMutex
	lastPollAt time.Time
	lastError  string
	lastChatID int64
}

// BotStatus describes the current Telegram Bot connection and polling state.
type BotStatus struct {
	Enabled    bool      `json:"enabled"`
	Connected  bool      `json:"connected"`
	BotID      int64     `json:"bot_id,omitempty"`
	Username   string    `json:"username,omitempty"`
	FirstName  string    `json:"first_name,omitempty"`
	LastChatID int64     `json:"last_chat_id,omitempty"`
	LastPollAt time.Time `json:"last_poll_at,omitempty"`
	LastError  string    `json:"last_error,omitempty"`
}

// Update mirrors a subset of Telegram's Update JSON object.
type Update struct {
	UpdateID int64    `json:"update_id"`
	Message  *Message `json:"message,omitempty"`
}

// Message mirrors a subset of Telegram's Message JSON object.
type Message struct {
	MessageID int64  `json:"message_id"`
	Chat      Chat   `json:"chat"`
	Text      string `json:"text"`
}

// Chat identifies a Telegram chat.
type Chat struct {
	ID int64 `json:"id"`
}

// NewFromEnv creates a Bot if TELEGRAM_BOT_TOKEN is set; otherwise returns nil.
func NewFromEnv() *Bot {
	tok := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
	if tok == "" {
		return nil
	}
	return &Bot{
		Token:      tok,
		BaseURL:    "https://api.telegram.org",
		HTTPClient: &http.Client{Timeout: 35 * time.Second},
	}
}

func (b *Bot) apiURL(method string) string {
	base := strings.TrimRight(b.BaseURL, "/")
	if base == "" {
		base = "https://api.telegram.org"
	}
	return fmt.Sprintf("%s/bot%s/%s", base, b.Token, method)
}

func redactSecret(s, secret string) string {
	if secret == "" || s == "" {
		return s
	}
	return strings.ReplaceAll(s, secret, "[REDACTED]")
}

func sanitizeTokenError(err error, token string) error {
	if err == nil || token == "" {
		return err
	}
	if ue, ok := err.(*url.Error); ok {
		return &url.Error{
			Op:  ue.Op,
			URL: redactSecret(ue.URL, token),
			Err: sanitizeTokenError(ue.Err, token),
		}
	}
	var ue *url.Error
	if errors.As(err, &ue) {
		ue.URL = redactSecret(ue.URL, token)
	}
	if strings.Contains(err.Error(), token) {
		return errors.New(redactSecret(err.Error(), token))
	}
	return err
}

// HandleUpdate processes an incoming Telegram update and returns the reply text.
func (b *Bot) HandleUpdate(u Update) string {
	if u.Message == nil {
		return ""
	}
	text := strings.TrimSpace(u.Message.Text)
	if text == "" {
		return ""
	}
	parts := strings.Fields(text)
	cmd := strings.ToLower(parts[0])
	if idx := strings.Index(cmd, "@"); idx != -1 {
		cmd = cmd[:idx]
	}
	arg := strings.TrimSpace(strings.TrimPrefix(text, parts[0]))

	now := time.Now().UTC()
	switch cmd {
	case "/start", "/help":
		return strings.Join([]string{
			"🔮 Astro & Divination Bot",
			"",
			"Доступные команды:",
			"/tarot [вопрос] — расклад Таро (3 карты)",
			"/rune [вопрос] — расклад Рун (3 Норны)",
			"/iching [вопрос] — гексаграмма И-Цзин",
			"/dice [вопрос] — Астрокубики (Планета · Знак · Дом)",
			"/lenormand [вопрос] — триплет Ленорман",
			"/sky — фон неба сейчас (Луна и ретро-планеты)",
			"/retro — календарь ретроградности на год",
			"/transit YYYY-MM-DD — краткий транзит дня для даты рождения",
		}, "\n")

	case "/tarot":
		return formatDivinationText(divination.Cast(divination.DivinationRequest{
			System: "tarot", Spread: "triplet_advice", Question: arg, Mode: "live", AllowReversed: true, At: now,
		}))
	case "/rune", "/runes":
		return formatDivinationText(divination.Cast(divination.DivinationRequest{
			System: "runes", Spread: "norns", Question: arg, Mode: "live", AllowReversed: true, At: now,
		}))
	case "/iching":
		return formatDivinationText(divination.Cast(divination.DivinationRequest{
			System: "iching", Spread: "coins_6", Question: arg, Mode: "live", At: now,
		}))
	case "/dice":
		return formatDivinationText(divination.Cast(divination.DivinationRequest{
			System: "astrodice", Spread: "three_dice", Question: arg, Mode: "live", At: now,
		}))
	case "/lenormand":
		return formatDivinationText(divination.Cast(divination.DivinationRequest{
			System: "lenormand", Spread: "len_3", Question: arg, Mode: "live", At: now,
		}))
	case "/sky":
		sky := divination.ComputeSkyBackdrop(now)
		retro := "нет"
		if len(sky.RetroPlanets) > 0 {
			retro = strings.Join(sky.RetroPlanets, ", ")
		}
		return fmt.Sprintf("🌃 Небо сейчас (%s)\nЛуна: %s (%d л.д., знак %s)\nРетроградны: %s\n%s",
			sky.Timestamp, sky.MoonPhase, sky.LunarDay, sky.MoonSign, retro, sky.Note)
	case "/retro":
		report := calendar.BuildRetrogradeYear(now.Year(), now)
		var lines []string
		lines = append(lines, fmt.Sprintf("↩️ Ретроградность %d:", report.Year))
		for _, w := range report.Windows {
			lines = append(lines, fmt.Sprintf("• %s %s (%s → %s): %s — %s (%d дн.)", w.Symbol, w.Body, w.StartSign, w.EndSign, w.StartDate, w.EndDate, w.Days))
		}
		return strings.Join(lines, "\n")
	case "/transit":
		if arg == "" {
			return "Укажите дату рождения: /transit YYYY-MM-DD (например, /transit 1990-05-15)"
		}
		bd, err := time.Parse("2006-01-02", strings.Fields(arg)[0])
		if err != nil {
			return "Неверный формат даты. Используйте YYYY-MM-DD, например: /transit 1990-05-15"
		}
		jdBirth := astro.JulianDay(bd.Add(12 * time.Hour))
		jdNow := astro.JulianDay(now)
		natal := astro.ComputeTropicalLongitudes(jdBirth)
		transit := astro.ComputeTropicalLongitudes(jdNow)
		sunSign := astro.Signs[int(astro.NormalizeDeg(natal["sun"])/30)%12]
		moonSign := astro.Signs[int(astro.NormalizeDeg(transit["moon"])/30)%12]
		return fmt.Sprintf("✨ Транзит на %s для %s\nНатальное Солнце: %s %s\nТранзитная Луна: %s %s\nГлавный совет: сверьте шаг с текущим лунным циклом.",
			now.Format("2006-01-02"), bd.Format("2006-01-02"), sunSign.Symbol, sunSign.Name, moonSign.Symbol, moonSign.Name)
	default:
		return "Неизвестная команда. Отправьте /help для списка команд."
	}
}

func formatDivinationText(res divination.DivinationResult, err error) string {
	if err != nil {
		return "Ошибка расчёта: " + err.Error()
	}
	var lines []string
	lines = append(lines, fmt.Sprintf("🔮 %s — %s", res.SystemName, res.SpreadName))
	if res.Question != "" {
		lines = append(lines, fmt.Sprintf("❓ Вопрос: %s", res.Question))
	}
	lines = append(lines, "")
	for _, it := range res.Items {
		rev := ""
		if it.Reversed {
			rev = " (перев.)"
		}
		lines = append(lines, fmt.Sprintf("%d. %s: %s %s%s — %s", it.Position, it.PositionName, it.Symbol, it.Name, rev, it.Meaning))
	}
	if res.IChing != nil {
		lines = append(lines, fmt.Sprintf("☯️ #%d %s %s: %s", res.IChing.PrimaryNumber, res.IChing.PrimarySymbol, res.IChing.PrimaryName, res.IChing.PrimarySummary))
		if res.IChing.NuclearNumber > 0 {
			lines = append(lines, fmt.Sprintf("🔍 Ядерная: #%d %s %s", res.IChing.NuclearNumber, res.IChing.NuclearSymbol, res.IChing.NuclearName))
		}
		if res.IChing.HasChanging {
			lines = append(lines, fmt.Sprintf("➡️ Переход: #%d %s %s", res.IChing.TransformedNumber, res.IChing.TransformedSymbol, res.IChing.TransformedName))
		}
	}
	lines = append(lines, "", "📝 Синтез: "+res.Synthesis)
	return strings.Join(lines, "\n")
}

// SendMessage posts a text reply to a Telegram chat.
func (b *Bot) SendMessage(ctx context.Context, chatID int64, text string) error {
	if b == nil || b.Token == "" || text == "" {
		return nil
	}
	client := b.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	payload, _ := json.Marshal(map[string]any{
		"chat_id": chatID,
		"text":    text,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.apiURL("sendMessage"), bytes.NewReader(payload))
	if err != nil {
		return sanitizeTokenError(err, b.Token)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return sanitizeTokenError(err, b.Token)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("telegram sendMessage status %d: %s", resp.StatusCode, redactSecret(strings.TrimSpace(string(raw)), b.Token))
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

// CheckStatus queries Telegram getMe and combines it with live polling metrics.
func (b *Bot) CheckStatus(ctx context.Context) BotStatus {
	var st BotStatus
	if rawChat := strings.TrimSpace(os.Getenv("TELEGRAM_CHAT_ID")); rawChat != "" {
		if id, err := strconv.ParseInt(rawChat, 10, 64); err == nil {
			st.LastChatID = id
		}
	}
	if b == nil || strings.TrimSpace(b.Token) == "" {
		return st
	}
	st.Enabled = true

	b.mu.RLock()
	st.LastPollAt = b.lastPollAt
	st.LastError = b.lastError
	if b.lastChatID != 0 {
		st.LastChatID = b.lastChatID
	}
	b.mu.RUnlock()

	client := b.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, b.apiURL("getMe"), nil)
	if err != nil {
		st.LastError = sanitizeTokenError(err, b.Token).Error()
		return st
	}
	resp, err := client.Do(req)
	if err != nil {
		st.LastError = sanitizeTokenError(err, b.Token).Error()
		return st
	}
	defer resp.Body.Close()

	var me struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
		Result      struct {
			ID        int64  `json:"id"`
			Username  string `json:"username"`
			FirstName string `json:"first_name"`
		} `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&me); err != nil {
		st.LastError = sanitizeTokenError(err, b.Token).Error()
		return st
	}
	if resp.StatusCode >= 300 || !me.OK {
		if me.Description != "" {
			st.LastError = redactSecret(me.Description, b.Token)
		} else {
			st.LastError = fmt.Sprintf("telegram getMe status %d", resp.StatusCode)
		}
		return st
	}
	st.Connected = true
	st.BotID = me.Result.ID
	st.Username = me.Result.Username
	st.FirstName = me.Result.FirstName
	return st
}

// SendTestMessage sends a verification message to chatID.
func (b *Bot) SendTestMessage(ctx context.Context, chatID int64, text string) error {
	if b == nil || strings.TrimSpace(b.Token) == "" {
		return fmt.Errorf("TELEGRAM_BOT_TOKEN не задан")
	}
	if chatID == 0 {
		return fmt.Errorf("укажите Chat ID получателя")
	}
	msg := strings.TrimSpace(text)
	if msg == "" {
		msg = fmt.Sprintf("✅ Тестовое сообщение от Astro Service (%s).\nTelegram-бот подключён и работает корректно!", time.Now().Format("2006-01-02 15:04:05"))
	}
	return b.SendMessage(ctx, chatID, msg)
}

// PollOnce performs a single getUpdates request and replies to any message updates.
func (b *Bot) PollOnce(ctx context.Context, offset int64) (int64, error) {
	if b == nil || b.Token == "" {
		return offset, nil
	}
	client := b.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	rawURL := fmt.Sprintf("%s?timeout=20&offset=%d", b.apiURL("getUpdates"), offset)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		err = sanitizeTokenError(err, b.Token)
		b.mu.Lock()
		b.lastError = err.Error()
		b.mu.Unlock()
		return offset, err
	}
	resp, err := client.Do(req)
	if err != nil {
		err = sanitizeTokenError(err, b.Token)
		b.mu.Lock()
		b.lastError = err.Error()
		b.mu.Unlock()
		return offset, err
	}
	defer resp.Body.Close()
	var body struct {
		OK          bool     `json:"ok"`
		Description string   `json:"description"`
		Result      []Update `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		err = sanitizeTokenError(err, b.Token)
		b.mu.Lock()
		b.lastError = err.Error()
		b.mu.Unlock()
		return offset, err
	}
	if resp.StatusCode >= 300 || !body.OK {
		msg := redactSecret(strings.TrimSpace(body.Description), b.Token)
		if msg == "" {
			msg = fmt.Sprintf("telegram getUpdates status %d", resp.StatusCode)
		} else if resp.StatusCode >= 300 {
			msg = fmt.Sprintf("telegram getUpdates status %d: %s", resp.StatusCode, msg)
		}
		err := errors.New(msg)
		b.mu.Lock()
		b.lastError = err.Error()
		b.mu.Unlock()
		return offset, err
	}
	b.mu.Lock()
	b.lastPollAt = time.Now().UTC()
	b.lastError = ""
	b.mu.Unlock()

	nextOffset := offset
	for _, u := range body.Result {
		if u.UpdateID >= nextOffset {
			nextOffset = u.UpdateID + 1
		}
		if u.Message != nil {
			if u.Message.Chat.ID != 0 {
				b.mu.Lock()
				b.lastChatID = u.Message.Chat.ID
				b.mu.Unlock()
			}
			reply := b.HandleUpdate(u)
			if reply != "" {
				if err := b.SendMessage(ctx, u.Message.Chat.ID, reply); err != nil {
					log.Printf("tgbot sendMessage error: %v", err)
				}
			}
		}
	}
	return nextOffset, nil
}

// Start runs the long-polling loop until ctx is canceled.
func (b *Bot) Start(ctx context.Context) {
	if b == nil || b.Token == "" {
		return
	}
	log.Printf("Telegram bot long-polling started")
	var offset int64
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		next, err := b.PollOnce(ctx, offset)
		if err != nil {
			log.Printf("tgbot poll error: %v", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(3 * time.Second):
			}
			continue
		}
		offset = next
	}
}
