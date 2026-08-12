package task

import (
	"context"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// ListTasksUsecase is the standalone implementation of the
// driver.TaskLister port.
type ListTasksUsecase struct {
	store repositories.TaskRepository
}

// NewListTasksUsecase wires the list-tasks use case.
func NewListTasksUsecase(store repositories.TaskRepository) driver.TaskLister {
	return &ListTasksUsecase{store: store}
}

// ListTasks returns tasks, optionally filtered by status.
func (u *ListTasksUsecase) ListTasks(ctx context.Context, status domain.Status) ([]domain.Task, error) {
	return u.store.List(ctx, status)
}
