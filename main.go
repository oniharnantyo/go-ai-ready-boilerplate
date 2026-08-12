// Package main is the entrypoint and composition root for the application.
package main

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
	_ "github.com/oniharnantyo/go-ai-ready-boilerplate/docs" // Swagger documentation
	"github.com/urfave/cli/v3"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/config"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/consumer"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/http"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/http/audit"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/http/health"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/http/task"
	migrateAdapter "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/migrate"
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

// @title			Tasks API
// @description	Example slice of the hexagonal Go boilerplate.
// @version		0.1.0
// @host			localhost:8080
// @BasePath		/
// @schemes		http https
func main() {
	cmd := &cli.Command{
		Name:  "app",
		Usage: "AI-ready Go boilerplate service",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "config",
				Aliases: []string{"c"},
				Value:   "config.yaml",
				Usage:   "path to configuration YAML file",
				Sources: cli.EnvVars("CONFIG_FILE"),
			},
		},
		Commands: []*cli.Command{
			{
				Name:    "api",
				Aliases: []string{"server", "start"},
				Usage:   "Start the HTTP API server",
				Action: func(ctx context.Context, c *cli.Command) error {
					return runServer(ctx, c.String("config"))
				},
			},
			{
				Name:  "migrate",
				Usage: "Apply SQL migrations using golang-migrate",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "dir",
						Aliases: []string{"d"},
						Value:   "migrations",
						Usage:   "directory containing migration files",
						Sources: cli.EnvVars("MIGRATIONS_DIR"),
					},
					&cli.StringFlag{
						Name:    "database-url",
						Aliases: []string{"db"},
						Usage:   "PostgreSQL connection URL (overrides database config from config file)",
						Sources: cli.EnvVars("DATABASE_URL"),
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {
					return runMigrate(ctx, c.String("config"), c.String("dir"), c.String("database-url"))
				},
			},
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			return runServer(ctx, c.String("config"))
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		logger.New("error").Error("fatal", "error", err)
		os.Exit(1)
	}
}

func runServer(ctx context.Context, cfgPath string) error {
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

func runMigrate(ctx context.Context, cfgPath, dir, dbURLOverride string) error {
	dbURL := dbURLOverride
	if dbURL == "" {
		cfg, err := config.Load(cfgPath)
		if err == nil {
			if dsn := cfg.PostgresDSN(); dsn != "" {
				dbURL = dsn
			}
		}
	}
	if dbURL == "" {
		return errors.New("database URL is required (set database.password in config.yaml, or pass --database-url / DATABASE_URL)")
	}

	logger.InitGlobal("info")

	// Create migrator instance using golang-migrate
	migrator, err := migrateAdapter.New(dbURL, dir)
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}
	defer func() {
		if err := migrator.Close(); err != nil {
			logger.Warn("failed to close migrator", "error", err)
		}
	}()

	// Apply migrations
	applied, err := migrator.Up(ctx)
	if err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}

	logger.Info("migration completed", "applied_count", applied)
	return nil
}
