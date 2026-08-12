// Package inmemorycache provides a concurrency-safe in-process implementation
// of the repositories.TaskCache driven port.
package inmemorycache

import (
	"context"
	"sync"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// TaskCache is a concurrency-safe in-memory implementation of repositories.TaskCache.
type TaskCache struct {
	mu    sync.RWMutex
	store map[domain.ID]domain.Task
}

// NewTaskCache returns an empty, ready-to-use TaskCache.
func NewTaskCache() repositories.TaskCache {
	return &TaskCache{store: make(map[domain.ID]domain.Task)}
}

// Get returns the cached task and true when the entry exists.
func (c *TaskCache) Get(_ context.Context, id domain.ID) (domain.Task, bool) {
	c.mu.RLock()
	t, ok := c.store[id]
	c.mu.RUnlock()
	return t, ok
}

// Set stores (or overwrites) a task entry in the cache.
func (c *TaskCache) Set(_ context.Context, t domain.Task) {
	c.mu.Lock()
	c.store[t.ID] = t
	c.mu.Unlock()
}

// Delete removes the entry for id; a no-op when the entry is absent.
func (c *TaskCache) Delete(_ context.Context, id domain.ID) {
	c.mu.Lock()
	delete(c.store, id)
	c.mu.Unlock()
}
