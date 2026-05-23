package states

import (
	"context"
	"fmt"
	log "log/slog"

	"github.com/kirill-shtrykov/go-telegram"
	"github.com/kirill-shtrykov/go-telegram/handlers"
	"github.com/kirill-shtrykov/telegram-santa/internal/i18n"
)

type ConfirmNameHandler struct {
	Bot Bot
	CH  *handlers.ConversationHandler
}

func (h *ConfirmNameHandler) CheckUpdate(update *telegram.Update) bool {
	return update.Message != nil
}

func (h *ConfirmNameHandler) HandleUpdate(_ context.Context, update *telegram.Update) error {
	chatID, err := update.ChatID()
	if err != nil {
		return fmt.Errorf("failed to get chat id: %w", err)
	}

	log.Debug("ConfirmNameHandler", "chat ID", chatID)

	name := update.Message.Text

	log.Debug("ConfirmNameHandler", "name", name)

	if err := h.CH.SaveDataToConversation(update, "name", name); err != nil {
		return fmt.Errorf("error: %w", err)
	}

	text := fmt.Sprintf("%s? %s", name, i18n.T("is-correct"))

	keyboard := telegram.NewInlineKeyboard([][]telegram.InlineKeyboardButton{
		{
			{Text: i18n.T("yes"), CallbackData: "yes"},
			{Text: i18n.T("no"), CallbackData: "no"},
		},
	})

	m := &telegram.OutgoingMessage{ChatID: chatID, Text: text, ReplyMarkup: keyboard}

	if err := h.Bot.SendMessage(m); err != nil {
		return fmt.Errorf("error send message: %w", err)
	}

	return nil
}

func (h *ConfirmNameHandler) NextState() string {
	return "name-callback"
}
