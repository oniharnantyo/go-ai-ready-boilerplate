package task

import (
	"context"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// TasksBatchCreator is the driver port for creating multiple tasks atomically in a transaction.
type TasksBatchCreator interface {
	CreateTasksBatch(ctx context.Context, in []CreateTaskInput) ([]domain.Task, error)
}
