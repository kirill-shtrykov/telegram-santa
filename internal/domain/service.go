package domain

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/google/uuid"
)

var ErrNotFound = errors.New("not found in data")

type Service struct {
	Repo Repository
}

func (s *Service) SaveData(ctx context.Context, data map[string]string) error {
	getField := func(key string) (string, error) {
		v, ok := data[key]
		if !ok || v == "" {
			return "", fmt.Errorf("%q: %w", key, ErrNotFound)
		}

		return v, nil
	}

	eventStr, err := getField("event")
	if err != nil {
		return err
	}

	eventID, err := uuid.Parse(eventStr)
	if err != nil {
		return fmt.Errorf("invalid event ID %q: %w", eventStr, err)
	}

	name, err := getField("name")
	if err != nil {
		return err
	}

	present, err := getField("present")
	if err != nil {
		return err
	}

	tgStr, err := getField("tg")
	if err != nil {
		return err
	}

	tgInt, err := strconv.ParseInt(tgStr, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid TG ID %q: %w", tgStr, err)
	}

	if err := s.Repo.CreatePlayer(ctx, eventID, name, tgInt, present); err != nil {
		return fmt.Errorf("failed to create player: %w", err)
	}

	return nil
}

func (s *Service) Events(ctx context.Context) ([]Event, error) {
	e, err := s.Repo.Event(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get events: %w", err)
	}

	return e, nil
}

func NewService(repo Repository) *Service {
	return &Service{Repo: repo}
}
