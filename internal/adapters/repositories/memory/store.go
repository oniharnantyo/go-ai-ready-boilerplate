// Package memory provides an in-process TaskRepository implementation,
// used for tests and zero-config local development.
package memory

import (
	"context"
	"sort"
	"sync"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// Store is a concurrency-safe in-memory TaskRepository.
type Store struct {
	mu    sync.RWMutex
	tasks map[domain.ID]domain.Task
}

// NewStore returns an empty Store satisfying repositories.TaskRepository.
func NewStore() repositories.TaskRepository {
	return &Store{tasks: make(map[domain.ID]domain.Task)}
}

func (s *Store) Create(ctx context.Context, t domain.Task) error {
	if state, ok := ctx.Value(txContextKey{}).(*txState); ok && state != nil {
		state.tasks[t.ID] = t
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks[t.ID] = t
	return nil
}

func (s *Store) GetByID(ctx context.Context, id domain.ID) (domain.Task, error) {
	if state, ok := ctx.Value(txContextKey{}).(*txState); ok && state != nil {
		t, ok := state.tasks[id]
		if !ok {
			return domain.Task{}, domain.ErrNotFound
		}
		return t, nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tasks[id]
	if !ok {
		return domain.Task{}, domain.ErrNotFound
	}
	return t, nil
}

func (s *Store) List(ctx context.Context, status domain.Status) ([]domain.Task, error) {
	if state, ok := ctx.Value(txContextKey{}).(*txState); ok && state != nil {
		out := make([]domain.Task, 0, len(state.tasks))
		for _, t := range state.tasks {
			if status == "" || t.Status == status {
				out = append(out, t)
			}
		}
		sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
		return out, nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		if status == "" || t.Status == status {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (s *Store) Update(ctx context.Context, t domain.Task) error {
	if state, ok := ctx.Value(txContextKey{}).(*txState); ok && state != nil {
		if _, ok := state.tasks[t.ID]; !ok {
			return domain.ErrNotFound
		}
		state.tasks[t.ID] = t
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[t.ID]; !ok {
		return domain.ErrNotFound
	}
	s.tasks[t.ID] = t
	return nil
}

func (s *Store) Delete(ctx context.Context, id domain.ID) error {
	if state, ok := ctx.Value(txContextKey{}).(*txState); ok && state != nil {
		delete(state.tasks, id)
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.tasks, id)
	return nil
}
