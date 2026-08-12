// Package domain contains the business entities of the service,
// one file per aggregate (task.go, and future product.go, ...).
// It must stay free of dependencies outside the standard library.
package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// ID identifies a task. Generation strategy is an infrastructure concern;
// the domain only requires non-empty identifiers.
type ID string

// Status models the lifecycle of a task.
type Status string

const (
	StatusTodo       Status = "TODO"
	StatusInProgress Status = "IN_PROGRESS"
	StatusDone       Status = "DONE"
)

var validStatuses = map[Status]bool{
	StatusTodo:       true,
	StatusInProgress: true,
	StatusDone:       true,
}

// allowedTransitions defines the state machine of a task.
var allowedTransitions = map[Status]map[Status]bool{
	StatusTodo:       {StatusInProgress: true, StatusDone: true},
	StatusInProgress: {StatusDone: true},
	// StatusDone is terminal.
}

const maxTitleLen = 200

// Domain-level errors. Repository implementations return ErrNotFound
// when a task is missing; the adapters map them to HTTP responses.
var (
	ErrNotFound      = errors.New("task not found")
	ErrTitleEmpty    = errors.New("task title must not be empty")
	ErrTitleTooLong  = errors.New("task title must be at most 200 characters")
	ErrInvalidID     = errors.New("task id must not be empty")
	ErrUnknownStatus = errors.New("unknown task status")
	ErrDueDateInPast = errors.New("due date must not be in the past")
)

// ErrStatusTransition describes an illegal status change.
type ErrStatusTransition struct {
	From Status
	To   Status
}

func (e *ErrStatusTransition) Error() string {
	return "invalid task status transition: " + string(e.From) + " -> " + string(e.To)
}

// Task is the aggregate root of the task slice.
type Task struct {
	ID          ID
	Title       string
	Description string
	Status      Status
	DueAt       *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// New creates a Task after validating its invariants.
// dueAt may be nil or a future time.
func New(id ID, title, description string, dueAt *time.Time, now time.Time) (Task, error) {
	if err := validateID(id); err != nil {
		return Task{}, err
	}
	if err := validateTitle(title); err != nil {
		return Task{}, err
	}
	if dueAt != nil && !dueAt.After(now) {
		return Task{}, ErrDueDateInPast
	}
	return Task{
		ID:          id,
		Title:       strings.TrimSpace(title),
		Description: strings.TrimSpace(description),
		Status:      StatusTodo,
		DueAt:       copyTime(dueAt),
		CreatedAt:   now.UTC(),
		UpdatedAt:   now.UTC(),
	}, nil
}

// Update modifies the mutable fields, re-validating the invariants.
func (t *Task) Update(title, description string, dueAt *time.Time, now time.Time) error {
	if err := validateTitle(title); err != nil {
		return err
	}
	if dueAt != nil && !dueAt.After(now) {
		return ErrDueDateInPast
	}
	t.Title = strings.TrimSpace(title)
	t.Description = strings.TrimSpace(description)
	t.DueAt = copyTime(dueAt)
	t.UpdatedAt = now.UTC()
	return nil
}

// ChangeStatus applies the state machine rules.
func (t *Task) ChangeStatus(next Status, now time.Time) error {
	if !validStatuses[next] {
		return fmt.Errorf("unmarshal status %q: %w", next, ErrUnknownStatus)
	}
	if next == t.Status {
		return nil
	}
	allowed := allowedTransitions[t.Status]
	if !allowed[next] {
		return &ErrStatusTransition{From: t.Status, To: next}
	}
	t.Status = next
	t.UpdatedAt = now.UTC()
	return nil
}

func validateID(id ID) error {
	if id == "" {
		return ErrInvalidID
	}
	return nil
}

func validateTitle(title string) error {
	if strings.TrimSpace(title) == "" {
		return ErrTitleEmpty
	}
	if len([]rune(title)) > maxTitleLen {
		return ErrTitleTooLong
	}
	return nil
}

func copyTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

// String is used in error messages.
func (s Status) String() string { return string(s) }
