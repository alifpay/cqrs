package workflow

import (
	"context"
	"fmt"

	"github.com/alifpay/cqrs/internal/app/command"
	"github.com/alifpay/cqrs/internal/domain/customer"
	"github.com/google/uuid"
)

type Activities struct {
	CustomerHandler *command.CustomerHandler
}

func (a *Activities) KYCCheck(ctx context.Context, customerID uuid.UUID) error {
	return a.CustomerHandler.CompleteKYC(ctx, customer.CompleteKYC{
		CustomerID: customerID,
		Score:      85,
	})
}

func (a *Activities) DocVerify(ctx context.Context, customerID uuid.UUID) error {
	return a.CustomerHandler.VerifyDocuments(ctx, customer.VerifyDocuments{
		CustomerID: customerID,
		DocumentID: fmt.Sprintf("DOC-%s", customerID.String()[:8]),
	})
}

func (a *Activities) AccountSetup(ctx context.Context, customerID uuid.UUID) error {
	return a.CustomerHandler.CreateAccount(ctx, customer.CreateAccount{
		CustomerID:    customerID,
		AccountNumber: fmt.Sprintf("ACC-%s", customerID.String()[:8]),
	})
}

func (a *Activities) Activate(ctx context.Context, customerID uuid.UUID) error {
	return a.CustomerHandler.Activate(ctx, customer.ActivateCustomer{
		CustomerID: customerID,
	})
}
