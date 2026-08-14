// Package bootstrap provides application composition and startup logic.
package bootstrap

import (
	"context"
	"errors"
	"fmt"
	nethttp "net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/config"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/consumer"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/http"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/http/audit"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/http/health"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/http/task"
	publishersMemory "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/publishers/memory"
	repoInMemCache "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/repositories/inmemorycache"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/repositories/memory"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/repositories/postgres"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories"
	auditUC "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/usecases/audit"
	taskUC "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/usecases/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/pkg/id"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/pkg/logger"
)

// Server bootstraps and starts the HTTP server with all dependencies wired.
func Server(ctx context.Context, cfgPath string) error {
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return err
	}

	// Initialize global logger singleton
	logger.InitGlobal(cfg.LogLevel)

	// --- storage adapter: store, audit log store & unit of work ---
	var (
		store      repositories.TaskRepository
		auditStore repositories.AuditLogRepository
		uow        repositories.UnitOfWork
		pingers    = make(map[string]health.Pinger)
	)
	if dbDSN := cfg.PostgresDSN(); dbDSN != "" {
		pool, err := pgxpool.New(ctx, dbDSN)
		if err != nil {
			return fmt.Errorf("connect to postgres: %w", err)
		}
		defer pool.Close()
		store = postgres.NewTaskRepository(pool)
		auditStore = postgres.NewAuditLogRepository(pool)
		uow = postgres.NewUnitOfWork(pool)
		pingers["postgres"] = postgres.NewPing(pool)
		logger.Info("using postgres store")
	} else {
		memStore := memory.NewStore()
		store = memStore
		auditStore = memory.NewAuditLogStore()
		uow = memory.NewUnitOfWork(memStore)
		pingers["memory"] = memory.NewPing()
		logger.Info("using in-memory store (set database.password in config.yaml for postgres)")
	}

	// --- application core: use cases, inited directly (no facade) ---
	newID := func() domain.ID { return domain.ID(id.New()) }
	recordAuditLogUC := auditUC.NewRecordAuditLogUsecase(auditStore, newID)
	listAuditLogsUC := auditUC.NewListAuditLogsUsecase(auditStore)

	// --- event consumer driver adapter (audit log event handler) ---
	auditConsumer := consumer.NewAuditConsumer(recordAuditLogUC)

	// --- event publisher driven adapter (with audit subscriber) ---
	eventPublisher := publishersMemory.NewPublisher(
		func(ctx context.Context, evt domain.TaskCreated) error {
			logger.Info("task created event published", "id", evt.Task.ID, "title", evt.Task.Title)
			return auditConsumer.HandleTaskCreated(ctx, evt)
		},
	)

	// --- in-memory task detail cache (shared across mutating use cases) ---
	taskCache := repoInMemCache.NewTaskCache()

	createTaskUC := taskUC.NewCreateTaskUsecase(store, eventPublisher, newID)
	createTasksBatchUC := taskUC.NewCreateTasksBatchUsecase(uow, store, eventPublisher, newID)
	tasks := task.NewHandler(
		createTaskUC,
		createTasksBatchUC,
		taskUC.NewGetTaskUsecase(store, taskCache),
		taskUC.NewListTasksUsecase(store),
		taskUC.NewUpdateTaskUsecase(store, taskCache),
		taskUC.NewChangeTaskStatusUsecase(store, taskCache),
		taskUC.NewDeleteTaskUsecase(store, taskCache),
	)
	auditHandler := audit.NewHandler(listAuditLogsUC)

	// --- event consumer driver adapter for task creation ---
	eventConsumer := consumer.NewTaskConsumer(createTaskUC)

	// --- HTTP adapter ---
	server := http.NewServer(tasks, auditHandler, health.NewHandler(pingers), cfg.CORSOrigins)
	e := server.Handler()

	sigCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Inbound channel for event-driven task creation
	taskEventCh := make(chan consumer.TaskCreateMessage, 64)
	go func() {
		if err := eventConsumer.Start(sigCtx, taskEventCh); err != nil && !errors.Is(err, context.Canceled) {
			logger.Warn("task event consumer stopped with error", "error", err)
		}
	}()

	errCh := make(chan error, 1)
	go func() {
		logger.Info("http server listening", "addr", cfg.HTTPAddr)
		errCh <- e.Start(cfg.HTTPAddr)
	}()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, nethttp.ErrServerClosed) {
			return err
		}
	case <-sigCtx.Done():
		logger.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := e.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown server: %w", err)
		}
	}
	return nil
}
