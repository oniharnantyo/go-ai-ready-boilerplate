package memory

import (
	"context"
	"testing"
	"time"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

func TestAuditLogStore_RecordAndList(t *testing.T) {
	store := NewAuditLogStore()
	ctx := context.Background()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	log1, _ := domain.NewAuditLog("log-1", "task", "t-1", "TASK_CREATED", "payload 1", now)
	log2, _ := domain.NewAuditLog("log-2", "task", "t-1", "TASK_STATUS_CHANGED", "payload 2", now.Add(time.Hour))
	log3, _ := domain.NewAuditLog("log-3", "task", "t-2", "TASK_CREATED", "payload 3", now.Add(2*time.Hour))

	_ = store.Record(ctx, log1)
	_ = store.Record(ctx, log2)
	_ = store.Record(ctx, log3)

	t1Logs, err := store.ListByEntity(ctx, "task", "t-1")
	if err != nil {
		t.Fatalf("ListByEntity failed: %v", err)
	}
	if len(t1Logs) != 2 {
		t.Fatalf("expected 2 logs for t-1, got %d", len(t1Logs))
	}

	all, err := store.List(ctx, 10)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("expected 3 logs total, got %d", len(all))
	}
}
