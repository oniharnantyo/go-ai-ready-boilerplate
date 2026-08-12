package memory

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

func TestUnitOfWork_Commit(t *testing.T) {
	store := NewStore()
	uow := NewUnitOfWork(store)
	ctx := context.Background()

	err := uow.Do(ctx, func(txCtx context.Context) error {
		now := time.Now()
		t1, err := domain.New("t1", "Task 1", "", nil, now)
		if err != nil {
			return err
		}
		t2, err := domain.New("t2", "Task 2", "", nil, now)
		if err != nil {
			return err
		}
		if err := store.Create(txCtx, t1); err != nil {
			return err
		}
		return store.Create(txCtx, t2)
	})
	if err != nil {
		t.Fatalf("uow.Do failed: %v", err)
	}

	tasks, err := store.List(ctx, "")
	if err != nil {
		t.Fatalf("store.List failed: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
}

func TestUnitOfWork_RollbackOnError(t *testing.T) {
	store := NewStore()
	uow := NewUnitOfWork(store)
	ctx := context.Background()

	sentinelErr := errors.New("something went wrong")

	err := uow.Do(ctx, func(txCtx context.Context) error {
		now := time.Now()
		t1, err := domain.New("t1", "Task 1", "", nil, now)
		if err != nil {
			return err
		}
		if err := store.Create(txCtx, t1); err != nil {
			return err
		}
		return sentinelErr
	})

	if !errors.Is(err, sentinelErr) {
		t.Fatalf("expected %v, got %v", sentinelErr, err)
	}

	tasks, err := store.List(ctx, "")
	if err != nil {
		t.Fatalf("store.List failed: %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("expected 0 tasks after rollback, got %d", len(tasks))
	}
}
