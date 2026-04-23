package deal

import (
	"encoding/json"
	"fmt"

	"github.com/alifpay/cqrs/internal/domain"
	"github.com/google/uuid"
)

type Status string

const (
	StatusOpen Status = "open"
	StatusWon  Status = "won"
	StatusLost Status = "lost"
)

const AggregateType = "Deal"

type Deal struct {
	domain.AggregateRoot
	CustomerID uuid.UUID
	Name       string
	Amount     float64
	Status     Status
}

func NewDeal(cmd CreateDeal) (*Deal, error) {
	if cmd.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if cmd.CustomerID == uuid.Nil {
		return nil, fmt.Errorf("customer_id is required")
	}

	d := &Deal{}
	d.ID = uuid.New()

	e, err := domain.NewEvent(d.ID, AggregateType, EventDealCreated, 1, DealCreatedData{
		CustomerID: cmd.CustomerID,
		Name:       cmd.Name,
		Amount:     cmd.Amount,
	})
	if err != nil {
		return nil, err
	}
	d.apply(e)
	d.TrackChange(e)
	return d, nil
}

func (d *Deal) Win() error {
	if d.Status != StatusOpen {
		return fmt.Errorf("deal must be open, got %s", d.Status)
	}
	e, err := domain.NewEvent(d.ID, AggregateType, EventDealWon, d.Version+1, DealWonData{})
	if err != nil {
		return err
	}
	d.apply(e)
	d.TrackChange(e)
	return nil
}

func (d *Deal) Lose(reason string) error {
	if d.Status != StatusOpen {
		return fmt.Errorf("deal must be open, got %s", d.Status)
	}
	e, err := domain.NewEvent(d.ID, AggregateType, EventDealLost, d.Version+1, DealLostData{Reason: reason})
	if err != nil {
		return err
	}
	d.apply(e)
	d.TrackChange(e)
	return nil
}

func (d *Deal) apply(e domain.Event) {
	switch e.EventType {
	case EventDealCreated:
		var data DealCreatedData
		json.Unmarshal(e.Data, &data)
		d.CustomerID = data.CustomerID
		d.Name = data.Name
		d.Amount = data.Amount
		d.Status = StatusOpen
	case EventDealWon:
		d.Status = StatusWon
	case EventDealLost:
		d.Status = StatusLost
	}
}

func LoadFromHistory(events []domain.Event) *Deal {
	d := &Deal{}
	for _, e := range events {
		d.apply(e)
		d.ID = e.AggregateID
		d.Version = e.Version
	}
	return d
}
