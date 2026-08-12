package task

import (
	"context"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// TaskLister is the driver port for listing tasks, optionally
// filtered by status (empty status = no filter).
type TaskLister interface {
	ListTasks(ctx context.Context, status domain.Status) ([]domain.Task, error)
}
