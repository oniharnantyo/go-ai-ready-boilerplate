// Package memory provides an in-process TaskRepository and UnitOfWork implementation.
package memory

import (
	"context"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

type txContextKey struct{}

type txState struct {
	tasks map[domain.ID]domain.Task
}

// UnitOfWork implements repositories.UnitOfWork for the in-memory store.
type UnitOfWork struct {
	store *Store
}

// NewUnitOfWork returns a new memory UnitOfWork.
func NewUnitOfWork(store repositories.TaskRepository) repositories.UnitOfWork {
	s, _ := store.(*Store)
	return &UnitOfWork{store: s}
}

// Do executes fn inside an isolated transactional state. If fn returns an error, changes are discarded.
func (u *UnitOfWork) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txContextKey{}).(*txState); ok {
		// Already inside a transaction; reuse existing context
		return fn(ctx)
	}

	u.store.mu.Lock()
	defer u.store.mu.Unlock()

	// Snapshot current store state
	snapshot := make(map[domain.ID]domain.Task, len(u.store.tasks))
	for k, v := range u.store.tasks {
		snapshot[k] = v
	}

	state := &txState{tasks: snapshot}
	txCtx := context.WithValue(ctx, txContextKey{}, state)

	if err := fn(txCtx); err != nil {
		return err
	}

	// Commit snapshot changes
	u.store.tasks = state.tasks
	return nil
}
