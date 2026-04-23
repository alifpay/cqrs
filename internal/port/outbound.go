package port

import (
	"context"

	"github.com/alifpay/cqrs/internal/domain"
	"github.com/google/uuid"
)

type EventStore interface {
	Save(ctx context.Context, events []domain.Event) error
	Load(ctx context.Context, aggregateID uuid.UUID) ([]domain.Event, error)
}

type WorkflowStarter interface {
	StartOnboarding(ctx context.Context, customerID uuid.UUID) error
}
