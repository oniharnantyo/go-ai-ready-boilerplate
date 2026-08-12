// Package domain contains the business entities and domain events.
package domain

import "time"

// TaskCreated is the domain event emitted when a task is created.
type TaskCreated struct {
	Task       Task
	OccurredAt time.Time
}
