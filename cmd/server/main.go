package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alifpay/cqrs/config"
	"github.com/alifpay/cqrs/internal/adapter/postgres"
	temporaladapter "github.com/alifpay/cqrs/internal/adapter/temporal"
	"github.com/alifpay/cqrs/internal/app/command"
	"github.com/alifpay/cqrs/internal/app/query"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.temporal.io/sdk/client"

	httpadapter "github.com/alifpay/cqrs/internal/adapter/http"
)

func main() {
	cfg := config.Load()

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}

	// Adapters
	projector := postgres.NewProjector(pool)
	eventStore := postgres.NewEventStore(pool, projector)
	customerReadRepo := postgres.NewCustomerReadRepo(pool)
	leadReadRepo := postgres.NewLeadReadRepo(pool)
	dealReadRepo := postgres.NewDealReadRepo(pool)

	// Temporal client
	tc, err := client.Dial(client.Options{HostPort: cfg.TemporalAddr})
	if err != nil {
		log.Fatalf("failed to connect to temporal: %v", err)
	}
	defer tc.Close()

	workflowStarter := temporaladapter.NewWorkflowStarter(tc, cfg.TemporalTaskQueue)

	// Command handlers
	customerCmd := command.NewCustomerHandler(eventStore, workflowStarter)
	leadCmd := command.NewLeadHandler(eventStore)
	dealCmd := command.NewDealHandler(eventStore)

	// Query handlers
	customerQuery := query.NewCustomerQuery(customerReadRepo)
	leadQuery := query.NewLeadQuery(leadReadRepo)
	dealQuery := query.NewDealQuery(dealReadRepo)

	// HTTP
	mux := http.NewServeMux()
	httpadapter.NewCustomerHandler(customerCmd, customerQuery).Register(mux)
	httpadapter.NewLeadHandler(leadCmd, leadQuery).Register(mux)
	httpadapter.NewDealHandler(dealCmd, dealQuery).Register(mux)

	handler := httpadapter.RecoveryMiddleware(httpadapter.LoggingMiddleware(mux))

	srv := &http.Server{
		Addr:         cfg.Addr(),
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("HTTP server listening on %s", cfg.Addr())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	srv.Shutdown(shutdownCtx)
}
