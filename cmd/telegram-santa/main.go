package main

import (
	"context"
	log "log/slog"
	"os"

	"github.com/kirill-shtrykov/telegram-santa/internal/app"
	"github.com/kirill-shtrykov/telegram-santa/internal/bot"
	"github.com/kirill-shtrykov/telegram-santa/internal/db"
	"github.com/kirill-shtrykov/telegram-santa/internal/domain"
	"github.com/kirill-shtrykov/telegram-santa/internal/i18n"
	"github.com/kirill-shtrykov/telegram-santa/pkg/flags"
)

var version = "dev"

func setupLogging(verbose bool) {
	log.Info("Telegram Santa - A server and web interface for running a Secret Santa event in Telegram")

	if verbose {
		log.SetLogLoggerLevel(log.LevelDebug)
		log.Debug("debug mode on")
	}
}

func run() int {
	f := flags.Parse()

	if f.Version {
		log.Info(version)

		return 0
	}

	setupLogging(f.Verbose)

	if f.BotToken == "" {
		log.Error("Bot token is required")

		return 1
	}

	if f.WebhookToken == "" {
		log.Error("Webhook token is required")

		return 1
	}

	if err := i18n.Load(f.Lang); err != nil {
		log.Error("Failed to load translation", log.Any("error", err))

		return 1
	}

	repo, err := db.New(f.Database)
	if err != nil {
		log.Error("Failed to initialize repository", log.Any("error", err))

		return 1
	}

	if err := repo.ApplyMigrations(context.Background()); err != nil {
		log.Error("Failed to apply migrations", log.Any("error", err))

		return 1
	}

	service := domain.NewService(repo)

	b, err := bot.NewBot(f.WebhookToken, f.BotToken, service)
	if err != nil {
		log.Error("Failed to create new bot", log.Any("error", err))

		return 1
	}

	events, err := service.Events(context.Background())
	if err != nil {
		log.Error("Failed to get events", log.Any("error", err))

		return 1
	}

	for _, e := range events {
		h, err := b.CreateConversationHandler(e.ID, e.Token, e.Price)
		if err != nil {
			log.Error("Failed to create conversation handler", log.Any("error", err))

			return 1
		}

		b.RegisterHandler(h)
	}

	server := app.New(f.Addr)

	server.RegisterHandler("/api/v1/", b)

	if err := server.Run(); err != nil {
		log.Error("Failed to run server", log.Any("error", err))

		return 1
	}

	return 0
}

func main() {
	os.Exit(run())
}
