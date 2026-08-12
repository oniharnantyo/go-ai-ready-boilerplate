package task

import (
	"context"
	"time"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// TaskUpdater is the driver port for partial updates of a task.
type TaskUpdater interface {
	UpdateTask(ctx context.Context, id domain.ID, in UpdateTaskInput) (domain.Task, error)
}

// UpdateTaskInput is a partial update: nil fields are left unchanged.
type UpdateTaskInput struct {
	Title       *string
	Description *string
	DueAt       *time.Time
}
