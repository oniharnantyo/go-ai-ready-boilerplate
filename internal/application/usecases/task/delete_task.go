package task

import (
	"context"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// DeleteTaskUsecase is the standalone implementation of the
// driver.TaskDeleter port.
type DeleteTaskUsecase struct {
	store repositories.TaskRepository
	cache repositories.TaskCache
}

// NewDeleteTaskUsecase wires the delete-task use case.
func NewDeleteTaskUsecase(store repositories.TaskRepository, cache repositories.TaskCache) driver.TaskDeleter {
	return &DeleteTaskUsecase{store: store, cache: cache}
}

// DeleteTask removes a task and invalidates its cache entry.
// Missing tasks are a no-op success.
func (u *DeleteTaskUsecase) DeleteTask(ctx context.Context, id domain.ID) error {
	if err := u.store.Delete(ctx, id); err != nil {
		return err
	}
	u.cache.Delete(ctx, id)
	return nil
}
