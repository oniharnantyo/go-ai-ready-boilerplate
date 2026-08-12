package domain

import (
	"errors"
	"testing"
	"time"
)

func TestNew_ValidTask_SetsDefaults(t *testing.T) {
	now := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
	due := now.Add(24 * time.Hour)

	got, err := New("id-1", "  buy milk  ", "do it", &due, now)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if got.ID != "id-1" {
		t.Errorf("ID = %q, want %q", got.ID, "id-1")
	}
	if got.Title != "buy milk" {
		t.Errorf("Title = %q, want trimmed title", got.Title)
	}
	if got.Status != StatusTodo {
		t.Errorf("Status = %q, want %q", got.Status, StatusTodo)
	}
	if got.CreatedAt != now {
		t.Errorf("CreatedAt = %v, want %v", got.CreatedAt, now)
	}
	if got.UpdatedAt != now {
		t.Errorf("UpdatedAt = %v, want %v", got.UpdatedAt, now)
	}
}

func TestNew_RejectsInvalidInputs(t *testing.T) {
	now := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
	past := now.Add(-time.Hour)
	long := string(make([]rune, 201))

	tests := []struct {
		name  string
		id    ID
		title string
		due   *time.Time
		want  error
	}{
		{"empty id", "", "ok", nil, ErrInvalidID},
		{"empty title", "id", "   ", nil, ErrTitleEmpty},
		{"too long title", "id", long, nil, ErrTitleTooLong},
		{"due in the past", "id", "ok", &past, ErrDueDateInPast},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(tt.id, tt.title, "", tt.due, now)
			if !errors.Is(err, tt.want) {
				t.Errorf("New() err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestTask_ChangeStatus_ValidTransitions(t *testing.T) {
	now := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
	task, err := New("id", "t", "", nil, now)
	if err != nil {
		t.Fatal(err)
	}

	if err := task.ChangeStatus(StatusInProgress, now.Add(time.Minute)); err != nil {
		t.Fatalf("TODO->IN_PROGRESS: %v", err)
	}
	if err := task.ChangeStatus(StatusDone, now.Add(2*time.Minute)); err != nil {
		t.Fatalf("IN_PROGRESS->DONE: %v", err)
	}
	// terminal: DONE must not go back
	err = task.ChangeStatus(StatusInProgress, now.Add(3*time.Minute))
	var transitionErr *ErrStatusTransition
	if !errors.As(err, &transitionErr) {
		t.Fatalf("DONE->IN_PROGRESS err = %v, want ErrStatusTransition", err)
	}
}

func TestChangeStatus_SameStatus_IsNoop(t *testing.T) {
	now := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
	task, err := New("id", "t", "", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := task.ChangeStatus(StatusTodo, now); err != nil {
		t.Errorf("same status transition = %v, want nil", err)
	}
	if task.Status != StatusTodo {
		t.Errorf("Status = %q", task.Status)
	}
}

func TestUpdate_RevalidatesInvariants(t *testing.T) {
	now := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
	task, err := New("id", "t", "", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := task.Update("  new title  ", "desc", nil, now.Add(time.Minute)); err != nil {
		t.Fatalf("Update() = %v", err)
	}
	if task.Title != "new title" {
		t.Errorf("Title = %q", task.Title)
	}
	if err := task.Update("", "", nil, now); !errors.Is(err, ErrTitleEmpty) {
		t.Errorf("Update() empty title err = %v, want ErrTitleEmpty", err)
	}
}
