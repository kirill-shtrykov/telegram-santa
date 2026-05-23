package handlers

import (
	"context"
	"errors"
	"fmt"
	log "log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kirill-shtrykov/go-telegram"
)

var (
	ErrConversationHandlerInvalid = errors.New("ConversationHandler must be at least per user or per chat")
	ErrInvalidConversationKey     = errors.New("failed get key for update")
	ErrStateNotRegistered         = errors.New("state not registered")
)

type Conversation struct {
	ID      uuid.UUID
	State   string
	Updated time.Time
	Data    map[string]string
}

func (c *Conversation) Reset() {
	c.State = "start"
	c.Data = make(map[string]string)
	c.Updated = time.Now()
}

type ConversationHandler struct {
	PerUser bool
	PerChat bool
	Cons    map[string]*Conversation
	States  map[string]StateHandler
	Timeout time.Duration
}

func (h *ConversationHandler) key(update *telegram.Update) (string, bool) {
	var parts []string

	if update.Message != nil {
		if h.PerChat {
			parts = append(parts, fmt.Sprintf("chat:%d", update.Message.Chat.ID))
		}

		if h.PerUser {
			parts = append(parts, fmt.Sprintf("user:%d", update.Message.From.ID))
		}

		return strings.Join(parts, ":"), true
	}

	if update.CallbackQuery != nil {
		if h.PerChat && update.CallbackQuery.Message != nil {
			parts = append(parts, fmt.Sprintf("chat:%d", update.CallbackQuery.Message.Chat.ID))
		}

		if h.PerUser {
			parts = append(parts, fmt.Sprintf("user:%d", update.CallbackQuery.From.ID))
		}

		return strings.Join(parts, ":"), true
	}

	return "", false
}

func (h *ConversationHandler) conv(key string) *Conversation {
	if c, ok := h.Cons[key]; ok {
		return c
	}

	c := &Conversation{
		ID:      uuid.UUID{},
		State:   "start",
		Updated: time.Now(),
		Data:    make(map[string]string),
	}

	h.Cons[key] = c

	return c
}

func (h *ConversationHandler) CheckUpdate(_ *telegram.Update) bool {
	return true
}

func (h *ConversationHandler) HandleUpdate(ctx context.Context, update *telegram.Update) error {
	key, ok := h.key(update)
	if !ok {
		return ErrInvalidConversationKey
	}

	log.Debug("ConversationHandler", "conversation key", key)

	c := h.conv(key)

	if h.Timeout > 0 && time.Since(c.Updated) > h.Timeout {
		log.Info("conversation timeout", "UUID", c.ID.String())
		c.Reset()
	}

	log.Debug("ConversationHandler: conversation", "state", c.State, "updated", c.Updated)

	state, ok := h.States[c.State]
	if !ok {
		c.Reset()

		return fmt.Errorf("%w: %s", ErrStateNotRegistered, c.State)
	}

	if !state.CheckUpdate(update) {
		return nil
	}

	if err := state.HandleUpdate(ctx, update); err != nil {
		return fmt.Errorf("failed to handle update: %w", err)
	}

	next := state.NextState()

	log.Debug("ConversationHandler", "next", next)

	c.State = state.NextState()
	c.Updated = time.Now()

	return nil
}

func (h *ConversationHandler) SaveDataToConversation(
	update *telegram.Update,
	key string,
	value string,
) error {
	convKey, ok := h.key(update)
	if !ok {
		return ErrInvalidConversationKey
	}

	log.Debug("ConversationHandler", "conversation key", convKey)

	c := h.conv(convKey)

	log.Debug("ConversationHandler", "key", key, "value", value)

	c.Data[key] = value

	return nil
}

func (h *ConversationHandler) ConversationData(
	update *telegram.Update,
) (map[string]string, error) {
	key, ok := h.key(update)
	if !ok {
		return nil, ErrInvalidConversationKey
	}

	c := h.conv(key)

	return c.Data, nil
}

func (h *ConversationHandler) RegisterHandler(name string, handler StateHandler) {
	h.States[name] = handler
}

func NewConversationHandler(perUser, perChat bool) (*ConversationHandler, error) {
	if !perUser && !perChat {
		return nil, ErrConversationHandlerInvalid
	}

	return &ConversationHandler{
		PerUser: perUser,
		PerChat: perChat,
		Cons:    make(map[string]*Conversation),
		States:  make(map[string]StateHandler),
		Timeout: 0,
	}, nil
}
