package port

import (
	"context"
	"time"

	"github.com/alifpay/cqrs/internal/domain"
	"github.com/google/uuid"
)

type CustomerView struct {
	ID            uuid.UUID `json:"id"`
	FullName      string    `json:"full_name"`
	Email         string    `json:"email"`
	Phone         string    `json:"phone"`
	Status        string    `json:"status"`
	AccountNumber string    `json:"account_number,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type CustomerReadRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*CustomerView, error)
	List(ctx context.Context, limit, offset int) ([]CustomerView, error)
}

type LeadView struct {
	ID        uuid.UUID `json:"id"`
	FullName  string    `json:"full_name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Source    string    `json:"source"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type LeadReadRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*LeadView, error)
	List(ctx context.Context, limit, offset int) ([]LeadView, error)
}

type DealView struct {
	ID         uuid.UUID `json:"id"`
	CustomerID uuid.UUID `json:"customer_id"`
	Name       string    `json:"name"`
	Amount     float64   `json:"amount"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type DealReadRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*DealView, error)
	List(ctx context.Context, limit, offset int) ([]DealView, error)
}

type Projector interface {
	Project(ctx context.Context, events []domain.Event) error
}
