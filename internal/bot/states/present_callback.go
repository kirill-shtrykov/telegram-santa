package states

import (
	"context"
	"fmt"
	"time"

	"github.com/kirill-shtrykov/go-telegram"
	"github.com/kirill-shtrykov/go-telegram/handlers"
	"github.com/kirill-shtrykov/telegram-santa/internal/i18n"
)

type ConfirmPresentCallback struct {
	Bot       Bot
	CH        *handlers.ConversationHandler
	nextState string
}

func (c *ConfirmPresentCallback) CheckUpdate(update *telegram.Update) bool {
	return update.CallbackQuery != nil
}

func (c *ConfirmPresentCallback) HandleUpdate(ctx context.Context, update *telegram.Update) error {
	answer := telegram.NewCallbackAnswer(update.CallbackQuery.ID, "", false, "", 0)

	if err := c.Bot.SendCallbackAnswer(answer); err != nil {
		return fmt.Errorf("error send callback answer: %w", err)
	}

	switch update.CallbackQuery.Data {
	case "yes":
		data, err := c.CH.ConversationData(update)
		if err != nil {
			return fmt.Errorf("failed to get data from conversation: %w", err)
		}

		if err := c.Bot.SaveData(ctx, data); err != nil {
			return fmt.Errorf("failed to save data: %w", err)
		}

		c.nextState = ""

		return c.sayGoodbye(update)
	case "no":
		c.nextState = "confirm-present"

		return c.askPresentAgain(update)
	}

	return nil
}

func (c *ConfirmPresentCallback) sayGoodbye(update *telegram.Update) error {
	chatID, err := update.ChatID()
	if err != nil {
		return fmt.Errorf("failed to get chat id: %w", err)
	}

	messages := []string{i18n.T("great"), i18n.T("write"), i18n.T("wait")}

	for _, m := range messages {
		if err := c.Bot.SendText(chatID, m); err != nil {
			return fmt.Errorf("error send message: %w", err)
		}

		time.Sleep(defaultMessageDelay)
	}

	return nil
}

func (c *ConfirmPresentCallback) askPresentAgain(update *telegram.Update) error {
	chatID, err := update.ChatID()
	if err != nil {
		return fmt.Errorf("failed to get chat id: %w", err)
	}

	messages := []string{i18n.T("hm"), i18n.T("lets-try-again"), i18n.T("ask-present")}

	for _, m := range messages {
		if err := c.Bot.SendText(chatID, m); err != nil {
			return fmt.Errorf("error send message: %w", err)
		}

		time.Sleep(defaultMessageDelay)
	}

	return nil
}

func (c *ConfirmPresentCallback) NextState() string {
	return c.nextState
}
