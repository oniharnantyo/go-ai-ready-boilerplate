package task

import (
	"context"
	"time"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// UpdateTaskUsecase is the standalone implementation of the
// driver.TaskUpdater port.
type UpdateTaskUsecase struct {
	store repositories.TaskRepository
	cache repositories.TaskCache
	now   func() time.Time
}

// NewUpdateTaskUsecase wires the update-task use case.
func NewUpdateTaskUsecase(store repositories.TaskRepository, cache repositories.TaskCache) driver.TaskUpdater {
	return &UpdateTaskUsecase{store: store, cache: cache, now: time.Now}
}

// UpdateTask applies a partial update to an existing task and invalidates
// the cache entry so subsequent reads reflect the new state.
func (u *UpdateTaskUsecase) UpdateTask(ctx context.Context, id domain.ID, in driver.UpdateTaskInput) (domain.Task, error) {
	t, err := u.store.GetByID(ctx, id)
	if err != nil {
		return domain.Task{}, err
	}
	now := u.now()
	title := t.Title
	if in.Title != nil {
		title = *in.Title
	}
	description := t.Description
	if in.Description != nil {
		description = *in.Description
	}
	dueAt := t.DueAt
	if in.DueAt != nil {
		dueAt = in.DueAt
	}
	if err := t.Update(title, description, dueAt, now); err != nil {
		return domain.Task{}, err
	}
	if err := u.store.Update(ctx, t); err != nil {
		return domain.Task{}, err
	}
	u.cache.Delete(ctx, id)
	return t, nil
}
