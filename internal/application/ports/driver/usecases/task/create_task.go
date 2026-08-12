package task

import (
	"context"
	"time"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// TaskCreator is the driver port for creating a task.
type TaskCreator interface {
	CreateTask(ctx context.Context, in CreateTaskInput) (domain.Task, error)
}

// CreateTaskInput is the port-level input of CreateTask.
type CreateTaskInput struct {
	Title       string
	Description string
	DueAt       *time.Time
}
