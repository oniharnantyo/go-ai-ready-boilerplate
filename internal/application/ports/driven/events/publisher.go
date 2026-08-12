// Package events defines driven port interfaces for publishing domain events.
package events

import (
	"context"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// TaskEventPublisher is the driven port for publishing task lifecycle events.
type TaskEventPublisher interface {
	PublishTaskCreated(ctx context.Context, event domain.TaskCreated) error
}
