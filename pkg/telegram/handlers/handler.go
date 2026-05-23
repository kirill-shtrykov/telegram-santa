package handlers

import (
	"context"

	"github.com/kirill-shtrykov/go-telegram"
)

type Handler interface {
	CheckUpdate(update *telegram.Update) bool
	HandleUpdate(ctx context.Context, update *telegram.Update) error
}

type StateHandler interface {
	CheckUpdate(update *telegram.Update) bool
	HandleUpdate(ctx context.Context, update *telegram.Update) error
	NextState() string
}

type Filter struct {
	operand string
	words   []string
}
