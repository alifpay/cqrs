package temporal

import (
	"github.com/alifpay/cqrs/internal/app/workflow"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

func NewWorker(c client.Client, taskQueue string, activities *workflow.Activities) worker.Worker {
	w := worker.New(c, taskQueue, worker.Options{})
	w.RegisterWorkflow(workflow.CustomerOnboarding)
	w.RegisterActivity(activities)
	return w
}
