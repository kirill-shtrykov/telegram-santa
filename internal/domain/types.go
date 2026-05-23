package domain

import "github.com/google/uuid"

type Player struct {
	ID      uuid.UUID
	EventID uuid.UUID
	Name    string
	Tg      int64
	Present string
}

type Event struct {
	ID    uuid.UUID
	Token string
	Price int64
}
