package task

import (
	"context"
	"time"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/events"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// CreateTaskUsecase is the standalone implementation of the
// driver.TaskCreator port.
type CreateTaskUsecase struct {
	store     repositories.TaskRepository
	publisher events.TaskEventPublisher
	id        func() domain.ID
	now       func() time.Time
}

// NewCreateTaskUsecase wires the create-task use case. newID handles
// identifier generation (infrastructure concern injected at the
// composition root).
func NewCreateTaskUsecase(
	store repositories.TaskRepository,
	publisher events.TaskEventPublisher,
	newID func() domain.ID,
) driver.TaskCreator {
	return &CreateTaskUsecase{store: store, publisher: publisher, id: newID, now: time.Now}
}

// CreateTask validates, persists, and publishes a new task.
func (u *CreateTaskUsecase) CreateTask(ctx context.Context, in driver.CreateTaskInput) (domain.Task, error) {
	now := u.now()
	t, err := domain.New(u.id(), in.Title, in.Description, in.DueAt, now)
	if err != nil {
		return domain.Task{}, err
	}
	if err := u.store.Create(ctx, t); err != nil {
		return domain.Task{}, err
	}
	if err := u.publisher.PublishTaskCreated(ctx, domain.TaskCreated{Task: t, OccurredAt: now}); err != nil {
		return domain.Task{}, err
	}
	return t, nil
}
