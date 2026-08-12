package task

import (
	"context"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// TaskDeleter is the driver port for removing a task
// (missing tasks are a no-op).
type TaskDeleter interface {
	DeleteTask(ctx context.Context, id domain.ID) error
}
