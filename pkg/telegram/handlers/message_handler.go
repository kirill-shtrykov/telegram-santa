package handlers

import (
	"context"
	"strings"

	"github.com/kirill-shtrykov/go-telegram"
)

type MessageHandler struct {
	filter  Filter
	handler func(ctx context.Context, update telegram.Update) error
}

func (h *MessageHandler) CheckUpdate(update telegram.Update) bool {
	if update.Message == nil {
		return false
	}

	for _, w := range h.filter.words {
		switch h.filter.operand {
		case "=":
			return update.Message.Text == w
		case "~":
			return strings.Contains(update.Message.Text, w)
		default:
			return false
		}
	}

	return false
}

func (h *MessageHandler) HandleUpdate(ctx context.Context, update telegram.Update) error {
	return h.handler(ctx, update)
}

func NewMessageHandler(
	filter Filter, handler func(ctx context.Context, update telegram.Update) error,
) *MessageHandler {
	return &MessageHandler{filter: filter, handler: handler}
}
