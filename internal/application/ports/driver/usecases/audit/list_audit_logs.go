package audit

import (
	"context"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// AuditLogLister is the driver port for querying audit log records.
type AuditLogLister interface {
	ListAuditLogs(ctx context.Context, entityName string, entityID domain.ID) ([]domain.AuditLog, error)
}
