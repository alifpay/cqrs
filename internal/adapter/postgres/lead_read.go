package postgres

import (
	"context"
	"fmt"

	"github.com/alifpay/cqrs/internal/port"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LeadReadRepo struct {
	pool *pgxpool.Pool
}

func NewLeadReadRepo(pool *pgxpool.Pool) *LeadReadRepo {
	return &LeadReadRepo{pool: pool}
}

func (r *LeadReadRepo) GetByID(ctx context.Context, id uuid.UUID) (*port.LeadView, error) {
	var v port.LeadView
	err := r.pool.QueryRow(ctx,
		`SELECT id, full_name, email, phone, source, status, created_at, updated_at
		 FROM leads_read WHERE id = $1`, id).
		Scan(&v.ID, &v.FullName, &v.Email, &v.Phone, &v.Source, &v.Status, &v.CreatedAt, &v.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("lead not found: %w", err)
	}
	return &v, nil
}

func (r *LeadReadRepo) List(ctx context.Context, limit, offset int) ([]port.LeadView, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, full_name, email, phone, source, status, created_at, updated_at
		 FROM leads_read ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var leads []port.LeadView
	for rows.Next() {
		var v port.LeadView
		if err := rows.Scan(&v.ID, &v.FullName, &v.Email, &v.Phone, &v.Source, &v.Status, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, err
		}
		leads = append(leads, v)
	}
	return leads, rows.Err()
}
