package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"astro-service/internal/auth"
	"astro-service/internal/tgbot"
	"astro-service/internal/version"
)

type telegramPageData struct {
	Version string
	User    *auth.User
	Status  tgbot.BotStatus
	ChatID  string
	Message string
	Notice  string
	Error   string
}

func (s *Server) currentTelegramStatus(r *http.Request) tgbot.BotStatus {
	if s.tgBot == nil {
		return tgbot.BotStatus{Enabled: false}
	}
	return s.tgBot.CheckStatus(r.Context())
}

func (s *Server) handleTelegramPage(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	st := s.currentTelegramStatus(r)
	chatID := ""
	if st.LastChatID != 0 {
		chatID = strconv.FormatInt(st.LastChatID, 10)
	}
	data := telegramPageData{
		Version: version.Version,
		User:    user,
		Status:  st,
		ChatID:  chatID,
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.tmpl.ExecuteTemplate(w, "telegram.html", data)
}

func (s *Server) handleTelegramTest(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	_ = r.ParseForm()
	chatRaw := strings.TrimSpace(r.FormValue("chat_id"))
	msg := strings.TrimSpace(r.FormValue("message"))

	st := s.currentTelegramStatus(r)
	data := telegramPageData{
		Version: version.Version,
		User:    user,
		Status:  st,
		ChatID:  chatRaw,
		Message: msg,
	}

	if s.tgBot == nil || !st.Enabled {
		data.Error = "Telegram-бот отключён: задайте TELEGRAM_BOT_TOKEN в .env и перезапустите сервер."
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = s.tmpl.ExecuteTemplate(w, "telegram.html", data)
		return
	}

	chatID, err := strconv.ParseInt(chatRaw, 10, 64)
	if err != nil || chatID == 0 {
		data.Error = "Неверный Chat ID: укажите числовой ID чата (например, 123456789)."
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = s.tmpl.ExecuteTemplate(w, "telegram.html", data)
		return
	}

	if err := s.tgBot.SendTestMessage(r.Context(), chatID, msg); err != nil {
		data.Error = "Ошибка отправки в Telegram: " + err.Error()
	} else {
		data.Notice = fmt.Sprintf("Тестовое сообщение успешно отправлено в чат %d!", chatID)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.tmpl.ExecuteTemplate(w, "telegram.html", data)
}

func (s *Server) handleAPITelegramStatus(w http.ResponseWriter, r *http.Request) {
	st := s.currentTelegramStatus(r)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(st)
}
