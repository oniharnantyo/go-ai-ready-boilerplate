package task

import (
	"context"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// TaskStatusChanger is the driver port for applying a task state
// transition (TODO -> IN_PROGRESS -> DONE; DONE is terminal).
type TaskStatusChanger interface {
	ChangeTaskStatus(ctx context.Context, id domain.ID, status domain.Status) (domain.Task, error)
}
