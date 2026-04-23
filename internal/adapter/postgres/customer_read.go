package postgres

import (
	"context"
	"fmt"

	"github.com/alifpay/cqrs/internal/port"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CustomerReadRepo struct {
	pool *pgxpool.Pool
}

func NewCustomerReadRepo(pool *pgxpool.Pool) *CustomerReadRepo {
	return &CustomerReadRepo{pool: pool}
}

func (r *CustomerReadRepo) GetByID(ctx context.Context, id uuid.UUID) (*port.CustomerView, error) {
	var v port.CustomerView
	err := r.pool.QueryRow(ctx,
		`SELECT id, full_name, email, phone, status, account_number, created_at, updated_at
		 FROM customers_read WHERE id = $1`, id).
		Scan(&v.ID, &v.FullName, &v.Email, &v.Phone, &v.Status, &v.AccountNumber, &v.CreatedAt, &v.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("customer not found: %w", err)
	}
	return &v, nil
}

func (r *CustomerReadRepo) List(ctx context.Context, limit, offset int) ([]port.CustomerView, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, full_name, email, phone, status, account_number, created_at, updated_at
		 FROM customers_read ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customers []port.CustomerView
	for rows.Next() {
		var v port.CustomerView
		if err := rows.Scan(&v.ID, &v.FullName, &v.Email, &v.Phone, &v.Status, &v.AccountNumber, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, err
		}
		customers = append(customers, v)
	}
	return customers, rows.Err()
}
