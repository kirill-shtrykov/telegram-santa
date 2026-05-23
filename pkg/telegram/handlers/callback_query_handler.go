package handlers

import (
	"context"
	log "log/slog"
	"regexp"

	"github.com/kirill-shtrykov/go-telegram"
)

type CallbackQueryHandler struct {
	handler func(ctx context.Context, update telegram.Update) error
	pattern string
}

func (h *CallbackQueryHandler) CheckUpdate(update telegram.Update) bool {
	if update.CallbackQuery == nil {
		return false
	}

	if h.pattern == "" {
		return true
	}

	match, err := regexp.MatchString(h.pattern, update.CallbackQuery.Data)
	if err != nil {
		log.Warn("callback query check error:", log.Any("error", err))
	}

	return match
}

func (h *CallbackQueryHandler) HandleUpdate(ctx context.Context, _ telegram.Client, update telegram.Update) error {
	return h.handler(ctx, update)
}

func NewCallbackQueryHandler(
	handler func(ctx context.Context, update telegram.Update) error,
	pattern string,
) *CallbackQueryHandler {
	return &CallbackQueryHandler{handler: handler, pattern: pattern}
}
