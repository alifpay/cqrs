package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/alifpay/cqrs/internal/domain"
	"github.com/alifpay/cqrs/internal/domain/customer"
	"github.com/alifpay/cqrs/internal/domain/deal"
	"github.com/alifpay/cqrs/internal/domain/lead"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Projector struct {
	pool *pgxpool.Pool
}

func NewProjector(pool *pgxpool.Pool) *Projector {
	return &Projector{pool: pool}
}

func (p *Projector) Project(ctx context.Context, events []domain.Event) error {
	for _, e := range events {
		switch e.AggregateType {
		case customer.AggregateType:
			if err := p.projectCustomer(ctx, e); err != nil {
				return err
			}
		case lead.AggregateType:
			if err := p.projectLead(ctx, e); err != nil {
				return err
			}
		case deal.AggregateType:
			if err := p.projectDeal(ctx, e); err != nil {
				return err
			}
		}
	}
	return nil
}

func (p *Projector) projectCustomer(ctx context.Context, e domain.Event) error {
	now := time.Now().UTC()
	switch e.EventType {
	case customer.EventCustomerCreated:
		var d customer.CustomerCreatedData
		json.Unmarshal(e.Data, &d)
		_, err := p.pool.Exec(ctx,
			`INSERT INTO customers_read (id, full_name, email, phone, status, created_at, updated_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			e.AggregateID, d.FullName, d.Email, d.Phone, "pending", now, now)
		return err
	case customer.EventKYCCompleted:
		_, err := p.pool.Exec(ctx,
			`UPDATE customers_read SET status = $1, updated_at = $2 WHERE id = $3`,
			"kyc_completed", now, e.AggregateID)
		return err
	case customer.EventDocsVerified:
		_, err := p.pool.Exec(ctx,
			`UPDATE customers_read SET status = $1, updated_at = $2 WHERE id = $3`,
			"docs_verified", now, e.AggregateID)
		return err
	case customer.EventAccountCreated:
		var d customer.AccountCreatedData
		json.Unmarshal(e.Data, &d)
		_, err := p.pool.Exec(ctx,
			`UPDATE customers_read SET status = $1, account_number = $2, updated_at = $3 WHERE id = $4`,
			"account_created", d.AccountNumber, now, e.AggregateID)
		return err
	case customer.EventCustomerActivated:
		_, err := p.pool.Exec(ctx,
			`UPDATE customers_read SET status = $1, updated_at = $2 WHERE id = $3`,
			"active", now, e.AggregateID)
		return err
	}
	return nil
}

func (p *Projector) projectLead(ctx context.Context, e domain.Event) error {
	now := time.Now().UTC()
	switch e.EventType {
	case lead.EventLeadCaptured:
		var d lead.LeadCapturedData
		json.Unmarshal(e.Data, &d)
		_, err := p.pool.Exec(ctx,
			`INSERT INTO leads_read (id, full_name, email, phone, source, status, created_at, updated_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			e.AggregateID, d.FullName, d.Email, d.Phone, d.Source, "new", now, now)
		return err
	case lead.EventLeadQualified:
		_, err := p.pool.Exec(ctx,
			`UPDATE leads_read SET status = $1, updated_at = $2 WHERE id = $3`,
			"qualified", now, e.AggregateID)
		return err
	case lead.EventLeadConverted:
		_, err := p.pool.Exec(ctx,
			`UPDATE leads_read SET status = $1, updated_at = $2 WHERE id = $3`,
			"converted", now, e.AggregateID)
		return err
	case lead.EventLeadDisqualified:
		_, err := p.pool.Exec(ctx,
			`UPDATE leads_read SET status = $1, updated_at = $2 WHERE id = $3`,
			"disqualified", now, e.AggregateID)
		return err
	}
	return nil
}

func (p *Projector) projectDeal(ctx context.Context, e domain.Event) error {
	now := time.Now().UTC()
	switch e.EventType {
	case deal.EventDealCreated:
		var d deal.DealCreatedData
		json.Unmarshal(e.Data, &d)
		_, err := p.pool.Exec(ctx,
			`INSERT INTO deals_read (id, customer_id, name, amount, status, created_at, updated_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			e.AggregateID, d.CustomerID, d.Name, d.Amount, "open", now, now)
		return err
	case deal.EventDealWon:
		_, err := p.pool.Exec(ctx,
			`UPDATE deals_read SET status = $1, updated_at = $2 WHERE id = $3`,
			"won", now, e.AggregateID)
		return err
	case deal.EventDealLost:
		_, err := p.pool.Exec(ctx,
			`UPDATE deals_read SET status = $1, updated_at = $2 WHERE id = $3`,
			"lost", now, e.AggregateID)
		return err
	}
	return nil
}
