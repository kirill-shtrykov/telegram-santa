package states

import (
	"context"
	"fmt"
	log "log/slog"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/kirill-shtrykov/go-telegram"
	"github.com/kirill-shtrykov/go-telegram/handlers"
	"github.com/kirill-shtrykov/telegram-santa/internal/i18n"
)

type GreetingsHandler struct {
	Bot        Bot
	CH         *handlers.ConversationHandler
	EventID    uuid.UUID
	EventToken string
}

func (h *GreetingsHandler) CheckUpdate(update *telegram.Update) bool {
	if update.Message == nil {
		return false
	}

	return update.Message.Text == h.EventToken
}

func (h *GreetingsHandler) HandleUpdate(_ context.Context, update *telegram.Update) error {
	chatID, err := update.ChatID()
	if err != nil {
		return fmt.Errorf("failed to get chat id: %w", err)
	}

	tg := strconv.Itoa(update.Message.From.ID)
	event := h.EventID.String()

	log.Debug("GreetingsHandler", "chat ID", chatID, "event", event, "tg", tg)

	if err := h.CH.SaveDataToConversation(update, "event", h.EventID.String()); err != nil {
		return fmt.Errorf("error: %w", err)
	}

	if err := h.CH.SaveDataToConversation(update, "tg", tg); err != nil {
		return fmt.Errorf("error: %w", err)
	}

	messages := []string{i18n.T("ho"), i18n.T("greetings"), i18n.T("ask-name")}

	for _, m := range messages {
		if err := h.Bot.SendText(chatID, m); err != nil {
			return fmt.Errorf("error send message: %w", err)
		}

		time.Sleep(defaultMessageDelay)
	}

	return nil
}

func (h *GreetingsHandler) NextState() string {
	return "confirm-name"
}
