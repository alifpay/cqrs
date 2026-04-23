package postgres

import (
	"context"
	"fmt"

	"github.com/alifpay/cqrs/internal/port"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DealReadRepo struct {
	pool *pgxpool.Pool
}

func NewDealReadRepo(pool *pgxpool.Pool) *DealReadRepo {
	return &DealReadRepo{pool: pool}
}

func (r *DealReadRepo) GetByID(ctx context.Context, id uuid.UUID) (*port.DealView, error) {
	var v port.DealView
	err := r.pool.QueryRow(ctx,
		`SELECT id, customer_id, name, amount, status, created_at, updated_at
		 FROM deals_read WHERE id = $1`, id).
		Scan(&v.ID, &v.CustomerID, &v.Name, &v.Amount, &v.Status, &v.CreatedAt, &v.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("deal not found: %w", err)
	}
	return &v, nil
}

func (r *DealReadRepo) List(ctx context.Context, limit, offset int) ([]port.DealView, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, customer_id, name, amount, status, created_at, updated_at
		 FROM deals_read ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deals []port.DealView
	for rows.Next() {
		var v port.DealView
		if err := rows.Scan(&v.ID, &v.CustomerID, &v.Name, &v.Amount, &v.Status, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, err
		}
		deals = append(deals, v)
	}
	return deals, rows.Err()
}
