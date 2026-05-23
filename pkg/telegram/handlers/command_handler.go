package handlers

import (
	"context"

	"github.com/kirill-shtrykov/go-telegram"
)

type CommandHandler struct {
	commands []string
	handler  func(ctx context.Context, update telegram.Update) error
}

func (h *CommandHandler) command(t string, e telegram.MessageEntity) string {
	return t[e.Offset+1 : e.Offset+e.Length]
}

func (h *CommandHandler) CheckUpdate(update telegram.Update) bool {
	if update.Message == nil || len(update.Message.Entities) == 0 {
		return false
	}

	for _, e := range update.Message.Entities {
		if e.Type != "bot_command" {
			continue
		}

		for _, c := range h.commands {
			if c == h.command(update.Message.Text, e) {
				return true
			}
		}
	}

	return false
}

func (h *CommandHandler) HandleUpdate(ctx context.Context, update telegram.Update) error {
	return h.handler(ctx, update)
}

func NewCommandHandler(
	commands []string, handler func(ctx context.Context, update telegram.Update) error,
) *CommandHandler {
	return &CommandHandler{commands: commands, handler: handler}
}
