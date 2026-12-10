package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"astro-service/internal/algorithms"
	"astro-service/internal/auth"
	"astro-service/internal/config"
	"astro-service/internal/store"
	"astro-service/internal/tgbot"
	"astro-service/internal/web"
)

func main() {
	if err := config.LoadDotEnv(".env"); err != nil {
		log.Fatalf("load .env error: %v", err)
	}

	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	authCfg, err := auth.LoadConfigFromEnv()
	if err != nil {
		log.Fatalf("auth config error: %v", err)
	}
	authMgr := auth.NewManager(authCfg)
	if authMgr.Enabled() {
		log.Printf("OAuth enabled (%s)", strings.Join(authMgr.ProviderNames(), ", "))
	} else {
		log.Printf("OAuth disabled (configure GOOGLE/GITHUB/YANDEX/OAUTH_* in .env to enable)")
	}

	reg := algorithms.NewRegistry()
	srv, err := web.NewServer(reg, authMgr)
	if err != nil {
		log.Fatalf("init server: %v", err)
	}

	dataFile := os.Getenv("DATA_FILE")
	if dataFile == "" {
		dataFile = "data/astro.json"
	}
	st, err := store.NewStore(dataFile)
	if err != nil {
		log.Fatalf("init store: %v", err)
	}
	srv.SetStore(st)
	log.Printf("Profile store loaded from %s", dataFile)

	if bot := tgbot.NewFromEnv(); bot != nil {
		srv.SetTelegramBot(bot)
		if authMgr.TelegramEnabled() && !strings.Contains(strings.Join(authMgr.ProviderNames(), ","), "Telegram (@") {
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				if st := bot.CheckStatus(ctx); st.Connected && st.Username != "" {
					authMgr.SetTelegramBotUsername(st.Username)
				}
			}()
		}
		go bot.Start(context.Background())
	} else {
		log.Printf("Telegram bot disabled (set TELEGRAM_BOT_TOKEN to enable)")
	}

	log.Printf("Astro service listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, srv.Routes()); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
