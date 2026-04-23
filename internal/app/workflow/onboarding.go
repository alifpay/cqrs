package workflow

import (
	"time"

	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

type OnboardingInput struct {
	CustomerID uuid.UUID
}

func CustomerOnboarding(ctx workflow.Context, input OnboardingInput) error {
	opts := workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			MaximumAttempts: 3,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, opts)

	var a *Activities

	if err := workflow.ExecuteActivity(ctx, a.KYCCheck, input.CustomerID).Get(ctx, nil); err != nil {
		return err
	}

	if err := workflow.ExecuteActivity(ctx, a.DocVerify, input.CustomerID).Get(ctx, nil); err != nil {
		return err
	}

	if err := workflow.ExecuteActivity(ctx, a.AccountSetup, input.CustomerID).Get(ctx, nil); err != nil {
		return err
	}

	if err := workflow.ExecuteActivity(ctx, a.Activate, input.CustomerID).Get(ctx, nil); err != nil {
		return err
	}

	return nil
}
