package query

import (
	"context"

	"github.com/alifpay/cqrs/internal/port"
	"github.com/google/uuid"
)

type CustomerQuery struct {
	repo port.CustomerReadRepository
}

func NewCustomerQuery(repo port.CustomerReadRepository) *CustomerQuery {
	return &CustomerQuery{repo: repo}
}

func (q *CustomerQuery) GetByID(ctx context.Context, id uuid.UUID) (*port.CustomerView, error) {
	return q.repo.GetByID(ctx, id)
}

func (q *CustomerQuery) List(ctx context.Context, limit, offset int) ([]port.CustomerView, error) {
	if limit <= 0 {
		limit = 20
	}
	return q.repo.List(ctx, limit, offset)
}
