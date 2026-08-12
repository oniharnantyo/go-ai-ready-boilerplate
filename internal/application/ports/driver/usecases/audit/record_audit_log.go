package audit

import (
	"context"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// AuditLogRecorder is the driver port for recording an audit log entry.
type AuditLogRecorder interface {
	RecordAuditLog(ctx context.Context, in RecordAuditLogInput) (domain.AuditLog, error)
}

// RecordAuditLogInput is the port-level input of RecordAuditLog.
type RecordAuditLogInput struct {
	EntityName string
	EntityID   domain.ID
	Action     string
	Payload    string
}
