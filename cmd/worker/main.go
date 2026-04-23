package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/alifpay/cqrs/config"
	"github.com/alifpay/cqrs/internal/adapter/postgres"
	temporaladapter "github.com/alifpay/cqrs/internal/adapter/temporal"
	"github.com/alifpay/cqrs/internal/app/command"
	"github.com/alifpay/cqrs/internal/app/workflow"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.temporal.io/sdk/client"
)

func main() {
	cfg := config.Load()

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	projector := postgres.NewProjector(pool)
	eventStore := postgres.NewEventStore(pool, projector)

	// Command handler used by activities (no workflow starter needed — avoids loops)
	customerCmd := command.NewCustomerHandler(eventStore, nil)

	// Temporal
	tc, err := client.Dial(client.Options{HostPort: cfg.TemporalAddr})
	if err != nil {
		log.Fatalf("failed to connect to temporal: %v", err)
	}
	defer tc.Close()

	activities := &workflow.Activities{
		CustomerHandler: customerCmd,
	}

	w := temporaladapter.NewWorker(tc, cfg.TemporalTaskQueue, activities)

	go func() {
		log.Println("Temporal worker starting...")
		if err := w.Run(nil); err != nil {
			log.Fatalf("worker failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down worker...")
	w.Stop()
}
