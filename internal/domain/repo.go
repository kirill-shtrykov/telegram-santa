package domain

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	AddEvent(ctx context.Context, id uuid.UUID, token string) error
	Event(ctx context.Context) ([]Event, error)
	DeleteEvent(ctx context.Context, id uuid.UUID) error
	CreatePlayer(ctx context.Context, event uuid.UUID, name string, tg int64, present string) error
	Player(ctx context.Context, id uuid.UUID) (Player, error)
	PlayersByEvent(ctx context.Context, id uuid.UUID) ([]Player, error)
	DeletePlayer(ctx context.Context, id uuid.UUID) error
	DeletePlayerByEvent(ctx context.Context, id uuid.UUID) error
}
