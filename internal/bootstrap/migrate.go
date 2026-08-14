// Package bootstrap provides application composition and startup logic.
package bootstrap

import (
	"context"
	"errors"
	"fmt"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/config"
	migrateAdapter "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/migrate"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/pkg/logger"
)

// Migrate applies database migrations using the configured migration adapter.
func Migrate(ctx context.Context, cfgPath, dir, dbURLOverride string) error {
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
