// Package memory provides an in-memory implementation of the TaskEventPublisher driven port.
package memory

import (
	"context"
	"sync"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/events"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// Subscriber is a callback function invoked when a TaskCreated event occurs.
type Subscriber func(ctx context.Context, evt domain.TaskCreated) error

// Publisher is an in-memory, thread-safe implementation of events.TaskEventPublisher driven port.
type Publisher struct {
	mu          sync.RWMutex
	events      []domain.TaskCreated
	subscribers []Subscriber
}

// NewPublisher creates an in-memory event publisher driven adapter returning the driven port interface.
func NewPublisher(subscribers ...Subscriber) events.TaskEventPublisher {
	subs := make([]Subscriber, len(subscribers))
	copy(subs, subscribers)
	return &Publisher{
		events:      make([]domain.TaskCreated, 0),
		subscribers: subs,
	}
}

// PublishTaskCreated records the event and notifies all registered subscribers.
func (p *Publisher) PublishTaskCreated(ctx context.Context, event domain.TaskCreated) error {
	p.mu.Lock()
	p.events = append(p.events, event)
	subs := make([]Subscriber, len(p.subscribers))
	copy(subs, p.subscribers)
	p.mu.Unlock()

	for _, sub := range subs {
		if err := sub(ctx, event); err != nil {
			return err
		}
	}
	return nil
}
