package states

import (
	"bytes"
	"context"
	"fmt"
	"text/template"
	"time"

	"github.com/kirill-shtrykov/go-telegram"
	"github.com/kirill-shtrykov/go-telegram/handlers"
	"github.com/kirill-shtrykov/telegram-santa/internal/i18n"
)

type ConfirmNameCallback struct {
	Bot        Bot
	CH         *handlers.ConversationHandler
	EventPrice int64
	nextState  string
}

type TemplateArgs struct {
	Price int64
}

func (c *ConfirmNameCallback) CheckUpdate(update *telegram.Update) bool {
	return update.CallbackQuery != nil
}

func (c *ConfirmNameCallback) HandleUpdate(ctx context.Context, update *telegram.Update) error {
	answer := telegram.NewCallbackAnswer(update.CallbackQuery.ID, "", false, "", 0)

	if err := c.Bot.SendCallbackAnswer(answer); err != nil {
		return fmt.Errorf("error send callback answer: %w", err)
	}

	switch update.CallbackQuery.Data {
	case "yes":
		c.nextState = "rules-callback"
		if err := c.tellRules(ctx, update); err != nil {
			return fmt.Errorf("error: %w", err)
		}
	case "no":
		c.nextState = "confirm-name"

		return c.askNameAgain(update)
	}

	return nil
}

func (c *ConfirmNameCallback) tellRules(_ context.Context, update *telegram.Update) error {
	chatID, err := update.ChatID()
	if err != nil {
		return fmt.Errorf("failed to get chat id: %w", err)
	}

	tmpl, err := template.New("rules").Parse(i18n.T("rules"))
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer

	args := TemplateArgs{Price: c.EventPrice}

	if err := tmpl.Execute(&buf, args); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	messages := []string{i18n.T("great"), i18n.T("lets-tell-rules"), buf.String()}

	for _, m := range messages {
		if err := c.Bot.SendText(chatID, m); err != nil {
			return fmt.Errorf("error send message: %w", err)
		}

		time.Sleep(defaultMessageDelay)
	}

	text := i18n.T("is-clear")

	keyboard := telegram.NewInlineKeyboard([][]telegram.InlineKeyboardButton{
		{
			{Text: i18n.T("yes"), CallbackData: "yes"},
			{Text: i18n.T("no"), CallbackData: "no"},
		},
	})

	m := &telegram.OutgoingMessage{ChatID: chatID, Text: text, ReplyMarkup: keyboard}

	if err := c.Bot.SendMessage(m); err != nil {
		return fmt.Errorf("error send message: %w", err)
	}

	return nil
}

func (c *ConfirmNameCallback) askNameAgain(update *telegram.Update) error {
	chatID, err := update.ChatID()
	if err != nil {
		return fmt.Errorf("failed to get chat id: %w", err)
	}

	messages := []string{i18n.T("hm"), i18n.T("lets-try-again"), i18n.T("ask-name")}

	for _, m := range messages {
		if err := c.Bot.SendText(chatID, m); err != nil {
			return fmt.Errorf("error send message: %w", err)
		}

		time.Sleep(defaultMessageDelay)
	}

	return nil
}

func (c *ConfirmNameCallback) NextState() string {
	return c.nextState
}
