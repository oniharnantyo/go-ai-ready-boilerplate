package task

import (
	"context"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// GetTaskUsecase is the standalone implementation of the
// driver.TaskGetter port.
type GetTaskUsecase struct {
	store repositories.TaskRepository
	cache repositories.TaskCache
}

// NewGetTaskUsecase wires the get-task use case.
func NewGetTaskUsecase(store repositories.TaskRepository, cache repositories.TaskCache) driver.TaskGetter {
	return &GetTaskUsecase{store: store, cache: cache}
}

// GetTask returns one task by id, using a lazy cache strategy:
//  1. Check the cache — return immediately on hit.
//  2. Fetch from the store on miss, populate the cache, and return.
func (u *GetTaskUsecase) GetTask(ctx context.Context, id domain.ID) (domain.Task, error) {
	if t, ok := u.cache.Get(ctx, id); ok {
		return t, nil
	}

	t, err := u.store.GetByID(ctx, id)
	if err != nil {
		return domain.Task{}, err
	}

	u.cache.Set(ctx, t)
	return t, nil
}
