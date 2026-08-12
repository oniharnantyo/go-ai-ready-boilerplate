package domain

import (
	"testing"
	"time"
)

func TestTaskCreated_EventStructure(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	task, err := New("t-1", "test title", "test desc", nil, now)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	evt := TaskCreated{
		Task:       task,
		OccurredAt: now,
	}

	if evt.Task.ID != "t-1" {
		t.Errorf("evt.Task.ID = %q, want %q", evt.Task.ID, "t-1")
	}
	if evt.OccurredAt != now {
		t.Errorf("evt.OccurredAt = %v, want %v", evt.OccurredAt, now)
	}
}
