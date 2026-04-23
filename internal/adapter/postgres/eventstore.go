package postgres

import (
	"context"

	"github.com/alifpay/cqrs/internal/domain"
	"github.com/alifpay/cqrs/internal/port"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EventStore struct {
	pool      *pgxpool.Pool
	projector port.Projector
}

func NewEventStore(pool *pgxpool.Pool, projector port.Projector) *EventStore {
	return &EventStore{pool: pool, projector: projector}
}

func (s *EventStore) Save(ctx context.Context, events []domain.Event) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, e := range events {
		_, err := tx.Exec(ctx,
			`INSERT INTO events (id, aggregate_id, aggregate_type, event_type, version, data, occurred_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			e.ID, e.AggregateID, e.AggregateType, e.EventType, e.Version, e.Data, e.OccurredAt,
		)
		if err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	// Synchronous projection
	if s.projector != nil {
		return s.projector.Project(ctx, events)
	}
	return nil
}

func (s *EventStore) Load(ctx context.Context, aggregateID uuid.UUID) ([]domain.Event, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, aggregate_id, aggregate_type, event_type, version, data, occurred_at
		 FROM events WHERE aggregate_id = $1 ORDER BY version`, aggregateID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var e domain.Event
		if err := rows.Scan(&e.ID, &e.AggregateID, &e.AggregateType, &e.EventType, &e.Version, &e.Data, &e.OccurredAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}
