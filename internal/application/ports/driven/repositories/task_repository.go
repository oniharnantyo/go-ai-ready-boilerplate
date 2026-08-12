// Package repositories declares the driven ports for persistence and repositories.
package repositories

import (
	"context"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// TaskRepository is the driven port for task persistence.
type TaskRepository interface {
	Create(ctx context.Context, t domain.Task) error
	GetByID(ctx context.Context, id domain.ID) (domain.Task, error)
	List(ctx context.Context, status domain.Status) ([]domain.Task, error)
	Update(ctx context.Context, t domain.Task) error
	Delete(ctx context.Context, id domain.ID) error
}
