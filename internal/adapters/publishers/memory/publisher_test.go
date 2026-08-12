package memory

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

func TestPublisher_PublishAndSubscribe(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	task, err := domain.New("t-1", "title", "desc", nil, now)
	if err != nil {
		t.Fatalf("domain.New() error = %v", err)
	}

	var received []domain.TaskCreated
	pub := NewPublisher(func(_ context.Context, evt domain.TaskCreated) error {
		received = append(received, evt)
		return nil
	})

	evt := domain.TaskCreated{Task: task, OccurredAt: now}
	if err := pub.PublishTaskCreated(ctx, evt); err != nil {
		t.Fatalf("PublishTaskCreated() error = %v", err)
	}

	if len(received) != 1 {
		t.Fatalf("subscriber received = %d, want 1", len(received))
	}
	if received[0].Task.ID != "t-1" {
		t.Errorf("received Task.ID = %q, want 't-1'", received[0].Task.ID)
	}
}

func TestPublisher_SubscriberError_Propagated(t *testing.T) {
	expectedErr := errors.New("subscriber failure")
	pub := NewPublisher(func(_ context.Context, _ domain.TaskCreated) error {
		return expectedErr
	})

	now := time.Now()
	task, _ := domain.New("t-1", "title", "", nil, now)
	err := pub.PublishTaskCreated(context.Background(), domain.TaskCreated{Task: task, OccurredAt: now})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("err = %v, want %v", err, expectedErr)
	}
}

func TestPublisher_ThreadSafety(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	task, _ := domain.New("t-1", "title", "", nil, now)

	var mu sync.Mutex
	var count int
	pub := NewPublisher(func(_ context.Context, _ domain.TaskCreated) error {
		mu.Lock()
		count++
		mu.Unlock()
		return nil
	})

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = pub.PublishTaskCreated(ctx, domain.TaskCreated{Task: task, OccurredAt: now})
		}()
	}
	wg.Wait()

	mu.Lock()
	finalCount := count
	mu.Unlock()

	if finalCount != 20 {
		t.Errorf("received count = %d, want 20", finalCount)
	}
}
