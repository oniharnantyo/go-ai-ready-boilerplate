// Package migrate provides database migration functionality using golang-migrate.
// It acts as a driven adapter for the migration infrastructure concern.
package migrate

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx" // Database driver
	_ "github.com/golang-migrate/migrate/v4/source/file"  // File source driver

	"github.com/oniharnantyo/go-ai-ready-boilerplate/pkg/logger"
)

// Migrator handles database migrations using golang-migrate library.
// It follows the hexagonal architecture pattern as a driven adapter.
type Migrator struct {
	m *migrate.Migrate
}

// New creates a new Migrator instance.
// The databaseURL should be a PostgreSQL connection string.
// The migrationsDir should point to the directory containing migration files.
func New(databaseURL, migrationsDir string) (*Migrator, error) {
	// Construct the source URL for file-based migrations
	sourceURL := fmt.Sprintf("file://%s", migrationsDir)

	m, err := migrate.New(sourceURL, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create migrator: %w", err)
	}

	// Set log function for better debugging
	m.Log = &migratorLogger{}

	return &Migrator{
		m: m,
	}, nil
}

// Up applies all pending migrations.
// It returns the number of migrations applied and any error encountered.
func (mg *Migrator) Up(ctx context.Context) (int, error) {
	// Add context deadline for migration operations
	_, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	// Get initial version to calculate applied migrations
	initialVersion, _, _ := mg.m.Version()

	// Apply migrations - returns error only
	err := mg.m.Up()
	if errors.Is(err, migrate.ErrNoChange) {
		logger.Info("no new migrations to apply")
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("apply migrations: %w", err)
	}

	// Get final version to calculate applied count
	finalVersion, _, err := mg.m.Version()
	if err != nil {
		logger.Info("migrations applied successfully")
		return 0, nil
	}

	applied := int(finalVersion) - int(initialVersion)
	logger.Info("migrations applied successfully", "applied", applied, "version", finalVersion)
	return applied, nil
}

// Down rolls back the most recently applied migration.
// Use with caution in production environments.
func (mg *Migrator) Down(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	if err := mg.m.Down(); errors.Is(err, migrate.ErrNoChange) {
		logger.Info("no migrations to rollback")
		return nil
	} else if err != nil {
		return fmt.Errorf("rollback migration: %w", err)
	}

	logger.Info("migration rolled back successfully")
	return nil
}

// Version returns the current migration version.
func (mg *Migrator) Version() (uint, bool, error) {
	version, dirty, err := mg.m.Version()
	if err != nil && !errors.Is(err, migrate.ErrNilVersion) {
		return 0, false, fmt.Errorf("get migration version: %w", err)
	}
	return version, dirty, nil
}

// Close closes the migrator and releases any resources.
func (mg *Migrator) Close() error {
	srcErr, dbErr := mg.m.Close()
	if srcErr != nil {
		return fmt.Errorf("close migrator source: %w", srcErr)
	}
	if dbErr != nil {
		return fmt.Errorf("close migrator database: %w", dbErr)
	}
	return nil
}

// migratorLogger adapts global logger to migrate.Logger interface
type migratorLogger struct{}

// Printf implements migrate.Logger interface
func (l *migratorLogger) Printf(format string, v ...any) {
	logger.Info(fmt.Sprintf(format, v...))
}

// Verbose implements migrate.Logger interface - returns whether verbose logging is enabled
func (l *migratorLogger) Verbose() bool {
	// We don't support verbose mode toggling, always return false
	return false
}
