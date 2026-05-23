package states

import (
	"context"
	"fmt"
	"time"

	"github.com/kirill-shtrykov/go-telegram"
	"github.com/kirill-shtrykov/telegram-santa/internal/i18n"
)

type ConfirmRulesCallback struct {
	Bot       Bot
	nextState string
}

func (c *ConfirmRulesCallback) CheckUpdate(update *telegram.Update) bool {
	return update.CallbackQuery != nil
}

func (c *ConfirmRulesCallback) HandleUpdate(ctx context.Context, update *telegram.Update) error {
	answer := telegram.NewCallbackAnswer(update.CallbackQuery.ID, "", false, "", 0)

	if err := c.Bot.SendCallbackAnswer(answer); err != nil {
		return fmt.Errorf("error send callback answer: %w", err)
	}

	switch update.CallbackQuery.Data {
	case "yes":
		c.nextState = "confirm-present"
		if err := c.askPresent(update); err != nil {
			return fmt.Errorf("error: %w", err)
		}
	case "no":
		c.nextState = "rules-callback"

		return c.tellRulesAgain(ctx, update)
	}

	return nil
}

func (c *ConfirmRulesCallback) askPresent(update *telegram.Update) error {
	chatID, err := update.ChatID()
	if err != nil {
		return fmt.Errorf("failed to get chat id: %w", err)
	}

	messages := []string{i18n.T("good"), i18n.T("ask-present")}

	for _, m := range messages {
		if err := c.Bot.SendText(chatID, m); err != nil {
			return fmt.Errorf("error send message: %w", err)
		}

		time.Sleep(defaultMessageDelay)
	}

	return nil
}

func (c *ConfirmRulesCallback) tellRulesAgain(ctx context.Context, update *telegram.Update) error {
	chatID, err := update.ChatID()
	if err != nil {
		return fmt.Errorf("failed to get chat id: %w", err)
	}

	messages := []string{i18n.T("hm"), i18n.T("read-again"), i18n.T("rules")}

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

func (c *ConfirmRulesCallback) NextState() string {
	return c.nextState
}
