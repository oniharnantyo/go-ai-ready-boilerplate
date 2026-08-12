// Package repositories declares the driven ports for persistence and repositories.
package repositories

import "context"

// UnitOfWork defines the driven port for managing transactional boundaries.
type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}
