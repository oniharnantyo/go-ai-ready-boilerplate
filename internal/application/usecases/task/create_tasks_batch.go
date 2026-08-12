package task

import (
	"context"
	"time"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/events"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// CreateTasksBatchUsecase is the standalone implementation of the
// driver.TasksBatchCreator port using UnitOfWork.
type CreateTasksBatchUsecase struct {
	uow       repositories.UnitOfWork
	store     repositories.TaskRepository
	publisher events.TaskEventPublisher
	id        func() domain.ID
	now       func() time.Time
}

// NewCreateTasksBatchUsecase wires the batch create task use case.
func NewCreateTasksBatchUsecase(
	uow repositories.UnitOfWork,
	store repositories.TaskRepository,
	publisher events.TaskEventPublisher,
	newID func() domain.ID,
) driver.TasksBatchCreator {
	return &CreateTasksBatchUsecase{
		uow:       uow,
		store:     store,
		publisher: publisher,
		id:        newID,
		now:       time.Now,
	}
}

// CreateTasksBatch validates, persists, and publishes multiple tasks atomically.
func (u *CreateTasksBatchUsecase) CreateTasksBatch(ctx context.Context, in []driver.CreateTaskInput) ([]domain.Task, error) {
	if len(in) == 0 {
		return []domain.Task{}, nil
	}

	now := u.now()
	tasks := make([]domain.Task, 0, len(in))

	// Validate and instantiate domain entities before transaction
	for _, item := range in {
		t, err := domain.New(u.id(), item.Title, item.Description, item.DueAt, now)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	// Persist all tasks atomically in a database transaction
	err := u.uow.Do(ctx, func(txCtx context.Context) error {
		for _, t := range tasks {
			if err := u.store.Create(txCtx, t); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Publish domain events after transaction commit
	for _, t := range tasks {
		if err := u.publisher.PublishTaskCreated(ctx, domain.TaskCreated{Task: t, OccurredAt: now}); err != nil {
			return nil, err
		}
	}

	return tasks, nil
}
