package task

import (
	"context"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// TaskGetter is the driver port for fetching one task by id.
type TaskGetter interface {
	GetTask(ctx context.Context, id domain.ID) (domain.Task, error)
}
