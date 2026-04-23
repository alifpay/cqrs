package temporal

import (
	"context"
	"fmt"

	"github.com/alifpay/cqrs/internal/app/workflow"
	"github.com/google/uuid"
	"go.temporal.io/sdk/client"
)

type WorkflowStarter struct {
	client    client.Client
	taskQueue string
}

func NewWorkflowStarter(c client.Client, taskQueue string) *WorkflowStarter {
	return &WorkflowStarter{client: c, taskQueue: taskQueue}
}

func (s *WorkflowStarter) StartOnboarding(ctx context.Context, customerID uuid.UUID) error {
	opts := client.StartWorkflowOptions{
		ID:        fmt.Sprintf("onboarding-%s", customerID.String()),
		TaskQueue: s.taskQueue,
	}
	_, err := s.client.ExecuteWorkflow(ctx, opts, workflow.CustomerOnboarding, workflow.OnboardingInput{
		CustomerID: customerID,
	})
	return err
}
