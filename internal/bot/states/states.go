package states

import (
	"context"
	"time"

	"github.com/kirill-shtrykov/go-telegram"
)

const defaultMessageDelay = 1 * time.Second

type Bot interface {
	SendMessage(message *telegram.OutgoingMessage) error
	SendText(chatID int64, text string) error
	SaveData(ctx context.Context, data map[string]string) error
	SendCallbackAnswer(answer *telegram.CallbackAnswer) error
}
