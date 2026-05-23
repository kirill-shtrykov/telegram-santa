package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	log "log/slog"

	"github.com/google/uuid"
	"github.com/kirill-shtrykov/telegram-santa/internal/db/generated"
	"github.com/kirill-shtrykov/telegram-santa/internal/domain"

	// Import sqlite driver
	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

type Repo struct {
	db      *sql.DB
	queries *generated.Queries
}

func (r *Repo) ApplyMigrations(ctx context.Context) error {
	entries, _ := migrationFS.ReadDir("migrations")

	for _, e := range entries {
		name := e.Name()

		sqlBytes, err := migrationFS.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("failed to read migration %s: %w", name, err)
		}

		sqlText := string(sqlBytes)

		log.Info("Applying migration", "name", name)

		_, err = r.db.ExecContext(ctx, sqlText)
		if err != nil {
			return fmt.Errorf("failed to apply migration %s: %w", name, err)
		}
	}

	return nil
}

func (r *Repo) AddEvent(ctx context.Context, id uuid.UUID, token string) error {
	err := r.queries.AddEvent(ctx, generated.AddEventParams{ID: id[:], Token: token})
	if err != nil {
		return fmt.Errorf("failed to create event: %w", err)
	}

	return nil
}

func (r *Repo) Event(ctx context.Context) ([]domain.Event, error) {
	e, err := r.queries.Event(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get events: %w", err)
	}

	return fromGeneratedEvents(e), nil
}

func (r *Repo) DeleteEvent(ctx context.Context, id uuid.UUID) error {
	err := r.queries.DeleteEvent(ctx, id[:])
	if err != nil {
		return fmt.Errorf("failed to delete event: %w", err)
	}

	return nil
}

func (r *Repo) CreatePlayer(ctx context.Context, event uuid.UUID, name string, tg int64, present string) error {
	err := r.queries.CreatePlayer(ctx,
		generated.CreatePlayerParams{Event: event[:], Name: name, Tg: tg, Present: present})
	if err != nil {
		return fmt.Errorf("failed to create player: %w", err)
	}

	return nil
}

func (r *Repo) Player(ctx context.Context, id uuid.UUID) (domain.Player, error) {
	p, err := r.queries.Player(ctx, id[:])
	if err != nil {
		return domain.Player{}, fmt.Errorf("failed to get players: %w", err)
	}

	return fromGeneratedPlayer(p), nil
}

func (r *Repo) PlayersByEvent(ctx context.Context, id uuid.UUID) ([]domain.Player, error) {
	ps, err := r.queries.PlayersByEvent(ctx, id[:])
	if err != nil {
		return nil, fmt.Errorf("failed to get players by event: %w", err)
	}

	return fromGeneratedPlayers(ps), nil
}

func (r *Repo) DeletePlayer(ctx context.Context, id uuid.UUID) error {
	err := r.queries.DeletePlayer(ctx, id[:])
	if err != nil {
		return fmt.Errorf("failed to delete player: %w", err)
	}

	return nil
}

func (r *Repo) DeletePlayerByEvent(ctx context.Context, id uuid.UUID) error {
	err := r.queries.DeletePlayersByEvent(ctx, id[:])
	if err != nil {
		return fmt.Errorf("failed to delete players by event: %w", err)
	}

	return nil
}

func New(filename string) (*Repo, error) {
	db, err := sql.Open("sqlite", filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open database file: %w", err)
	}

	queries := generated.New(db)

	return &Repo{db: db, queries: queries}, nil
}

func fromGeneratedPlayer(p generated.Player) domain.Player {
	var id uuid.UUID
	copy(id[:], p.ID)

	var event uuid.UUID
	copy(event[:], p.Event)

	return domain.Player{
		ID:      id,
		EventID: event,
		Name:    p.Name,
		Tg:      p.Tg,
		Present: p.Present,
	}
}

func fromGeneratedPlayers(ps []generated.Player) []domain.Player {
	players := make([]domain.Player, len(ps))

	for i, p := range ps {
		players[i] = fromGeneratedPlayer(p)
	}

	return players
}

func fromGeneratedEvent(e generated.Event) domain.Event {
	var id uuid.UUID
	copy(id[:], e.ID)

	return domain.Event{
		ID:    id,
		Token: e.Token,
	}
}

func fromGeneratedEvents(es []generated.Event) []domain.Event {
	events := make([]domain.Event, len(es))

	for i, e := range es {
		events[i] = fromGeneratedEvent(e)
	}

	return events
}
