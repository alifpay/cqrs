package command

import (
	"context"

	"github.com/alifpay/cqrs/internal/domain/customer"
	"github.com/alifpay/cqrs/internal/port"
	"github.com/google/uuid"
)

type CustomerHandler struct {
	eventStore      port.EventStore
	workflowStarter port.WorkflowStarter
}

func NewCustomerHandler(es port.EventStore, ws port.WorkflowStarter) *CustomerHandler {
	return &CustomerHandler{eventStore: es, workflowStarter: ws}
}

func (h *CustomerHandler) Create(ctx context.Context, cmd customer.CreateCustomer) (uuid.UUID, error) {
	c, err := customer.NewCustomer(cmd)
	if err != nil {
		return uuid.Nil, err
	}

	if err := h.eventStore.Save(ctx, c.GetChanges()); err != nil {
		return uuid.Nil, err
	}

	if h.workflowStarter != nil {
		if err := h.workflowStarter.StartOnboarding(ctx, c.GetID()); err != nil {
			return uuid.Nil, err
		}
	}

	return c.GetID(), nil
}

func (h *CustomerHandler) CompleteKYC(ctx context.Context, cmd customer.CompleteKYC) error {
	events, err := h.eventStore.Load(ctx, cmd.CustomerID)
	if err != nil {
		return err
	}

	c := customer.LoadFromHistory(events)
	if err := c.CompleteKYC(cmd.Score); err != nil {
		return err
	}

	return h.eventStore.Save(ctx, c.GetChanges())
}

func (h *CustomerHandler) VerifyDocuments(ctx context.Context, cmd customer.VerifyDocuments) error {
	events, err := h.eventStore.Load(ctx, cmd.CustomerID)
	if err != nil {
		return err
	}

	c := customer.LoadFromHistory(events)
	if err := c.VerifyDocuments(cmd.DocumentID); err != nil {
		return err
	}

	return h.eventStore.Save(ctx, c.GetChanges())
}

func (h *CustomerHandler) CreateAccount(ctx context.Context, cmd customer.CreateAccount) error {
	events, err := h.eventStore.Load(ctx, cmd.CustomerID)
	if err != nil {
		return err
	}

	c := customer.LoadFromHistory(events)
	if err := c.CreateAccount(cmd.AccountNumber); err != nil {
		return err
	}

	return h.eventStore.Save(ctx, c.GetChanges())
}

func (h *CustomerHandler) Activate(ctx context.Context, cmd customer.ActivateCustomer) error {
	events, err := h.eventStore.Load(ctx, cmd.CustomerID)
	if err != nil {
		return err
	}

	c := customer.LoadFromHistory(events)
	if err := c.Activate(); err != nil {
		return err
	}

	return h.eventStore.Save(ctx, c.GetChanges())
}
