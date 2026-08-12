package memory

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

func newTask(t *testing.T, id string) domain.Task {
	t.Helper()
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	got, err := domain.New(domain.ID(id), "title "+id, "", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestStore_CRUD(t *testing.T) {
	ctx := context.Background()
	s := NewStore()

	if err := s.Create(ctx, newTask(t, "a")); err != nil {
		t.Fatal(err)
	}
	if err := s.Create(ctx, newTask(t, "b")); err != nil {
		t.Fatal(err)
	}

	got, err := s.GetByID(ctx, "a")
	if err != nil || got.ID != "a" {
		t.Fatalf("GetByID = %v, %v", got, err)
	}

	if _, err := s.GetByID(ctx, "zz"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("GetByID(missing) err = %v", err)
	}

	all, err := s.List(ctx, "")
	if err != nil || len(all) != 2 {
		t.Fatalf("List() = %v, %v", all, err)
	}

	if err := got.ChangeStatus(domain.StatusDone, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := s.Update(ctx, got); err != nil {
		t.Fatal(err)
	}
	updated, _ := s.GetByID(ctx, "a")
	if updated.Status != domain.StatusDone {
		t.Errorf("Status = %q", updated.Status)
	}

	done, _ := s.List(ctx, domain.StatusDone)
	if len(done) != 1 {
		t.Errorf("filtered list len = %d, want 1", len(done))
	}

	if err := s.Delete(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetByID(ctx, "a"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("after delete err = %v", err)
	}
}

func TestStore_UpdateMissing_NotFound(t *testing.T) {
	s := NewStore()
	if err := s.Update(context.Background(), newTask(t, "x")); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update(missing) err = %v", err)
	}
}

func TestStore_ConcurrentSafe(t *testing.T) {
	s := NewStore()
	ctx := context.Background()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_ = s.Create(ctx, newTask(t, string(rune('a'+i))))
		}(i)
	}
	wg.Wait()
	all, err := s.List(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 50 {
		t.Errorf("len = %d, want 50", len(all))
	}
}
