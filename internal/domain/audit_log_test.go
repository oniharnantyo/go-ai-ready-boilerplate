package domain

import (
	"errors"
	"testing"
	"time"
)

func TestNewAuditLog_Valid(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	log, err := NewAuditLog("log-1", "task", "task-100", "TASK_CREATED", `{"title":"hello"}`, now)
	if err != nil {
		t.Fatalf("NewAuditLog failed: %v", err)
	}

	if log.ID != "log-1" {
		t.Errorf("ID = %q, want 'log-1'", log.ID)
	}
	if log.EntityName != "task" {
		t.Errorf("EntityName = %q, want 'task'", log.EntityName)
	}
	if log.EntityID != "task-100" {
		t.Errorf("EntityID = %q, want 'task-100'", log.EntityID)
	}
	if log.Action != "TASK_CREATED" {
		t.Errorf("Action = %q, want 'TASK_CREATED'", log.Action)
	}
}

func TestNewAuditLog_Invariants(t *testing.T) {
	now := time.Now()

	_, err := NewAuditLog("", "task", "t-1", "ACTION", "", now)
	if !errors.Is(err, ErrInvalidID) {
		t.Errorf("expected ErrInvalidID, got %v", err)
	}

	_, err = NewAuditLog("id-1", "", "t-1", "ACTION", "", now)
	if !errors.Is(err, ErrAuditEntityEmpty) {
		t.Errorf("expected ErrAuditEntityEmpty, got %v", err)
	}

	_, err = NewAuditLog("id-1", "task", "t-1", "   ", "", now)
	if !errors.Is(err, ErrAuditActionEmpty) {
		t.Errorf("expected ErrAuditActionEmpty, got %v", err)
	}
}
