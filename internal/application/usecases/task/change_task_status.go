package task

import (
	"context"
	"time"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// ChangeTaskStatusUsecase is the standalone implementation of the
// driver.TaskStatusChanger port.
type ChangeTaskStatusUsecase struct {
	store repositories.TaskRepository
	cache repositories.TaskCache
	now   func() time.Time
}

// NewChangeTaskStatusUsecase wires the change-status use case.
func NewChangeTaskStatusUsecase(store repositories.TaskRepository, cache repositories.TaskCache) driver.TaskStatusChanger {
	return &ChangeTaskStatusUsecase{store: store, cache: cache, now: time.Now}
}

// ChangeTaskStatus applies a state transition and invalidates the cache entry
// so the next GetTask reflects the updated status.
func (u *ChangeTaskStatusUsecase) ChangeTaskStatus(ctx context.Context, id domain.ID, status domain.Status) (domain.Task, error) {
	t, err := u.store.GetByID(ctx, id)
	if err != nil {
		return domain.Task{}, err
	}
	if err := t.ChangeStatus(status, u.now()); err != nil {
		return domain.Task{}, err
	}
	if err := u.store.Update(ctx, t); err != nil {
		return domain.Task{}, err
	}
	u.cache.Delete(ctx, id)
	return t, nil
}
