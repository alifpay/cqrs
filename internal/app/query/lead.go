package query

import (
	"context"

	"github.com/alifpay/cqrs/internal/port"
	"github.com/google/uuid"
)

type LeadQuery struct {
	repo port.LeadReadRepository
}

func NewLeadQuery(repo port.LeadReadRepository) *LeadQuery {
	return &LeadQuery{repo: repo}
}

func (q *LeadQuery) GetByID(ctx context.Context, id uuid.UUID) (*port.LeadView, error) {
	return q.repo.GetByID(ctx, id)
}

func (q *LeadQuery) List(ctx context.Context, limit, offset int) ([]port.LeadView, error) {
	if limit <= 0 {
		limit = 20
	}
	return q.repo.List(ctx, limit, offset)
}
