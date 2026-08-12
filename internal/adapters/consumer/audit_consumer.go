// Package consumer provides driver event adapters that consume events and call driver ports.
package consumer

import (
	"context"
	"fmt"

	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/audit"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/pkg/logger"
)

// AuditConsumer is a driver adapter that processes domain events and records audit logs via driver.AuditLogRecorder.
type AuditConsumer struct {
	recorder driver.AuditLogRecorder
}

// NewAuditConsumer creates a new AuditConsumer driver adapter.
func NewAuditConsumer(recorder driver.AuditLogRecorder) *AuditConsumer {
	return &AuditConsumer{
		recorder: recorder,
	}
}

// HandleTaskCreated records an audit log entry for a TaskCreated domain event.
func (c *AuditConsumer) HandleTaskCreated(ctx context.Context, evt domain.TaskCreated) error {
	in := driver.RecordAuditLogInput{
		EntityName: "task",
		EntityID:   evt.Task.ID,
		Action:     "TASK_CREATED",
		Payload:    fmt.Sprintf("title: %s", evt.Task.Title),
	}
	logEntry, err := c.recorder.RecordAuditLog(ctx, in)
	if err != nil {
		logger.Error("failed to record audit log for task created", "task_id", evt.Task.ID, "error", err)
		return fmt.Errorf("audit task created: %w", err)
	}
	logger.Info("audit log recorded for task created", "audit_id", logEntry.ID, "task_id", evt.Task.ID)
	return nil
}
