package query

import (
	"context"

	"github.com/alifpay/cqrs/internal/port"
	"github.com/google/uuid"
)

type DealQuery struct {
	repo port.DealReadRepository
}

func NewDealQuery(repo port.DealReadRepository) *DealQuery {
	return &DealQuery{repo: repo}
}

func (q *DealQuery) GetByID(ctx context.Context, id uuid.UUID) (*port.DealView, error) {
	return q.repo.GetByID(ctx, id)
}

func (q *DealQuery) List(ctx context.Context, limit, offset int) ([]port.DealView, error) {
	if limit <= 0 {
		limit = 20
	}
	return q.repo.List(ctx, limit, offset)
}
