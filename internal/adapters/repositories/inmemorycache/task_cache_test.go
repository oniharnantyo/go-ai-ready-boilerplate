package inmemorycache_test

import (
	"context"
	"testing"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/repositories/inmemorycache"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

func seedTask(id domain.ID) domain.Task {
	return domain.Task{ID: id, Title: "task " + string(id), Status: domain.StatusTodo}
}

func TestGet_Miss(t *testing.T) {
	c := inmemorycache.NewTaskCache()
	_, ok := c.Get(context.Background(), "missing")
	if ok {
		t.Error("expected cache miss, got hit")
	}
}

func TestSetAndGet_Hit(t *testing.T) {
	c := inmemorycache.NewTaskCache()
	task := seedTask("id-1")
	c.Set(context.Background(), task)

	got, ok := c.Get(context.Background(), task.ID)
	if !ok {
		t.Fatal("expected cache hit, got miss")
	}
	if got.ID != task.ID || got.Title != task.Title {
		t.Errorf("got %+v, want %+v", got, task)
	}
}

func TestDelete_RemovesEntry(t *testing.T) {
	c := inmemorycache.NewTaskCache()
	task := seedTask("id-del")
	c.Set(context.Background(), task)

	c.Delete(context.Background(), task.ID)

	_, ok := c.Get(context.Background(), task.ID)
	if ok {
		t.Error("expected cache miss after Delete, got hit")
	}
}

func TestDelete_MissingIsNoop(t *testing.T) {
	c := inmemorycache.NewTaskCache()
	// Must not panic on a non-existent key
	c.Delete(context.Background(), "does-not-exist")
}

func TestSet_Overwrites(t *testing.T) {
	c := inmemorycache.NewTaskCache()
	task := seedTask("id-overwrite")
	c.Set(context.Background(), task)

	updated := task
	updated.Title = "updated"
	c.Set(context.Background(), updated)

	got, ok := c.Get(context.Background(), task.ID)
	if !ok {
		t.Fatal("expected hit after overwrite")
	}
	if got.Title != "updated" {
		t.Errorf("Title = %q, want \"updated\"", got.Title)
	}
}
