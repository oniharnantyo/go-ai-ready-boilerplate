package consumer

import (
	"context"
	"errors"
	"testing"
	"time"

	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/audit"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

type fakeAuditRecorder struct {
	records []driver.RecordAuditLogInput
	err     error
}

var _ driver.AuditLogRecorder = (*fakeAuditRecorder)(nil)

func (f *fakeAuditRecorder) RecordAuditLog(_ context.Context, in driver.RecordAuditLogInput) (domain.AuditLog, error) {
	if f.err != nil {
		return domain.AuditLog{}, f.err
	}
	f.records = append(f.records, in)
	return domain.AuditLog{
		ID:         "audit-1",
		EntityName: in.EntityName,
		EntityID:   in.EntityID,
		Action:     in.Action,
		Payload:    in.Payload,
		CreatedAt:  time.Now(),
	}, nil
}

func TestAuditConsumer_HandleTaskCreated(t *testing.T) {
	recorder := &fakeAuditRecorder{}
	consumer := NewAuditConsumer(recorder)

	now := time.Now()
	task, err := domain.New("task-123", "Important Task", "description", nil, now)
	if err != nil {
		t.Fatalf("New task failed: %v", err)
	}

	evt := domain.TaskCreated{
		Task:       task,
		OccurredAt: now,
	}

	if err := consumer.HandleTaskCreated(context.Background(), evt); err != nil {
		t.Fatalf("HandleTaskCreated failed: %v", err)
	}

	if len(recorder.records) != 1 {
		t.Fatalf("expected 1 audit record, got %d", len(recorder.records))
	}
	rec := recorder.records[0]
	if rec.EntityName != "task" || rec.EntityID != "task-123" || rec.Action != "TASK_CREATED" {
		t.Errorf("unexpected record data: %+v", rec)
	}
}

func TestAuditConsumer_HandleTaskCreated_Error(t *testing.T) {
	expectedErr := errors.New("db error")
	recorder := &fakeAuditRecorder{err: expectedErr}
	consumer := NewAuditConsumer(recorder)

	task, _ := domain.New("task-1", "title", "", nil, time.Now())
	err := consumer.HandleTaskCreated(context.Background(), domain.TaskCreated{Task: task})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected %v, got %v", expectedErr, err)
	}
}
