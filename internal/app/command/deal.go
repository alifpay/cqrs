package command

import (
	"context"

	"github.com/alifpay/cqrs/internal/domain/deal"
	"github.com/alifpay/cqrs/internal/port"
	"github.com/google/uuid"
)

type DealHandler struct {
	eventStore port.EventStore
}

func NewDealHandler(es port.EventStore) *DealHandler {
	return &DealHandler{eventStore: es}
}

func (h *DealHandler) Create(ctx context.Context, cmd deal.CreateDeal) (uuid.UUID, error) {
	d, err := deal.NewDeal(cmd)
	if err != nil {
		return uuid.Nil, err
	}
	if err := h.eventStore.Save(ctx, d.GetChanges()); err != nil {
		return uuid.Nil, err
	}
	return d.GetID(), nil
}

func (h *DealHandler) Win(ctx context.Context, cmd deal.WinDeal) error {
	events, err := h.eventStore.Load(ctx, cmd.DealID)
	if err != nil {
		return err
	}
	d := deal.LoadFromHistory(events)
	if err := d.Win(); err != nil {
		return err
	}
	return h.eventStore.Save(ctx, d.GetChanges())
}

func (h *DealHandler) Lose(ctx context.Context, cmd deal.LoseDeal) error {
	events, err := h.eventStore.Load(ctx, cmd.DealID)
	if err != nil {
		return err
	}
	d := deal.LoadFromHistory(events)
	if err := d.Lose(cmd.Reason); err != nil {
		return err
	}
	return h.eventStore.Save(ctx, d.GetChanges())
}
