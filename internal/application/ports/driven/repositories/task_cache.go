package repositories

import (
	"context"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// TaskCache is the driven port for in-process task detail caching.
// Implementations are expected to be concurrency-safe.
type TaskCache interface {
	// Get returns the cached task and true when the entry exists.
	Get(ctx context.Context, id domain.ID) (domain.Task, bool)
	// Set stores (or overwrites) a task entry.
	Set(ctx context.Context, t domain.Task)
	// Delete removes a task entry; a no-op when the entry is absent.
	Delete(ctx context.Context, id domain.ID)
}
