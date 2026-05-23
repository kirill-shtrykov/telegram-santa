package bot

import (
	"context"
	"encoding/json"
	"fmt"
	log "log/slog"
	"net/http"

	"github.com/google/uuid"
	"github.com/kirill-shtrykov/go-telegram"
	"github.com/kirill-shtrykov/go-telegram/handlers"
	"github.com/kirill-shtrykov/telegram-santa/internal/bot/states"
	"github.com/kirill-shtrykov/telegram-santa/internal/domain"
)

type TelegramBot struct {
	Client       *telegram.Client
	WebhookToken string
	Handlers     []handlers.Handler
	Service      *domain.Service
}

func (b *TelegramBot) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var update telegram.Update

	t := r.Header.Get("X-Telegram-Bot-Api-Secret-Token")
	if t != b.WebhookToken {
		log.Error("wrong webhook token:", log.String("token", t))
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, "401 Unauthorized")

		return
	}

	err := json.NewDecoder(r.Body).Decode(&update)
	if err != nil {
		log.Error("update parsing failed:", log.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "500 Internal Server Error")

		return
	}

	log.Debug("Update:", log.Any("update", update))

	for _, h := range b.Handlers {
		if h.CheckUpdate(&update) {
			if err := h.HandleUpdate(r.Context(), &update); err != nil {
				log.Error("handling update failed:", log.Any("error", err))
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Fprint(w, "500 Internal Server Error")

				return
			}
		}
	}
}

func (b *TelegramBot) RegisterHandler(h handlers.Handler) {
	b.Handlers = append(b.Handlers, h)
}

func (b *TelegramBot) SendMessage(message *telegram.OutgoingMessage) error {
	if _, err := b.Client.SendMessage(message); err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	return nil
}

func (b *TelegramBot) SendText(chatID int64, text string) error {
	m := &telegram.OutgoingMessage{ChatID: chatID, Text: text}

	return b.SendMessage(m)
}

func (b *TelegramBot) SendCallbackAnswer(answer *telegram.CallbackAnswer) error {
	if _, err := b.Client.SendCallbackAnswer(answer); err != nil {
		return fmt.Errorf("failed to send callback answer: %w", err)
	}

	return nil
}

func (b *TelegramBot) SaveData(ctx context.Context, data map[string]string) error {
	if err := b.Service.SaveData(ctx, data); err != nil {
		return fmt.Errorf("failed to save data: %w", err)
	}

	return nil
}

func (b *TelegramBot) CreateConversationHandler(
	eventID uuid.UUID,
	eventToken string,
	eventPrice int64,
) (*handlers.ConversationHandler, error) {
	h, err := handlers.NewConversationHandler(true, true)
	if err != nil {
		return nil, fmt.Errorf("failed to create conversation handler: %w", err)
	}

	h.RegisterHandler("start", &states.GreetingsHandler{Bot: b, CH: h, EventID: eventID, EventToken: eventToken})
	h.RegisterHandler("confirm-name", &states.ConfirmNameHandler{Bot: b, CH: h})
	h.RegisterHandler("name-callback", &states.ConfirmNameCallback{Bot: b, CH: h, EventPrice: eventPrice})
	h.RegisterHandler("rules-callback", &states.ConfirmRulesCallback{Bot: b})
	h.RegisterHandler("confirm-present", &states.ConfirmPresentHandler{Bot: b, CH: h})
	h.RegisterHandler("present-callback", &states.ConfirmPresentCallback{Bot: b, CH: h})

	return h, nil
}

func NewBot(webhookToken string, telegramToken string, service *domain.Service) (*TelegramBot, error) {
	c, err := telegram.NewClient(telegramToken)
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}

	b := &TelegramBot{Client: c, WebhookToken: webhookToken, Service: service}

	return b, nil
}
