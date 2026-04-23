package command

import (
	"context"

	"github.com/alifpay/cqrs/internal/domain/lead"
	"github.com/alifpay/cqrs/internal/port"
	"github.com/google/uuid"
)

type LeadHandler struct {
	eventStore port.EventStore
}

func NewLeadHandler(es port.EventStore) *LeadHandler {
	return &LeadHandler{eventStore: es}
}

func (h *LeadHandler) Capture(ctx context.Context, cmd lead.CaptureLead) (uuid.UUID, error) {
	l, err := lead.NewLead(cmd)
	if err != nil {
		return uuid.Nil, err
	}
	if err := h.eventStore.Save(ctx, l.GetChanges()); err != nil {
		return uuid.Nil, err
	}
	return l.GetID(), nil
}

func (h *LeadHandler) Qualify(ctx context.Context, cmd lead.QualifyLead) error {
	events, err := h.eventStore.Load(ctx, cmd.LeadID)
	if err != nil {
		return err
	}
	l := lead.LoadFromHistory(events)
	if err := l.Qualify(); err != nil {
		return err
	}
	return h.eventStore.Save(ctx, l.GetChanges())
}

func (h *LeadHandler) Convert(ctx context.Context, cmd lead.ConvertLead) error {
	events, err := h.eventStore.Load(ctx, cmd.LeadID)
	if err != nil {
		return err
	}
	l := lead.LoadFromHistory(events)
	if err := l.Convert(cmd.CustomerID); err != nil {
		return err
	}
	return h.eventStore.Save(ctx, l.GetChanges())
}

func (h *LeadHandler) Disqualify(ctx context.Context, cmd lead.DisqualifyLead) error {
	events, err := h.eventStore.Load(ctx, cmd.LeadID)
	if err != nil {
		return err
	}
	l := lead.LoadFromHistory(events)
	if err := l.Disqualify(cmd.Reason); err != nil {
		return err
	}
	return h.eventStore.Save(ctx, l.GetChanges())
}
