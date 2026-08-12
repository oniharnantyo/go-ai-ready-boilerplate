// Package repositories declares the driven ports for persistence and repositories.
package repositories

import (
	"context"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// AuditLogRepository is the driven port for persisting and querying audit log records.
type AuditLogRepository interface {
	Record(ctx context.Context, log domain.AuditLog) error
	ListByEntity(ctx context.Context, entityName string, entityID domain.ID) ([]domain.AuditLog, error)
	List(ctx context.Context, limit int) ([]domain.AuditLog, error)
}
