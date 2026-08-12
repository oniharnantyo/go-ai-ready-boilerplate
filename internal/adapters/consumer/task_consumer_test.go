package consumer

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

type fakeCreator struct {
	mu      sync.Mutex
	created []domain.Task
	err     error
	nextID  int
}

var _ driver.TaskCreator = (*fakeCreator)(nil)

func (f *fakeCreator) CreateTask(_ context.Context, in driver.CreateTaskInput) (domain.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return domain.Task{}, f.err
	}
	f.nextID++
	id := domain.ID(string(rune('a' + f.nextID - 1)))
	task, err := domain.New(id, in.Title, in.Description, in.DueAt, time.Now())
	if err != nil {
		return domain.Task{}, err
	}
	f.created = append(f.created, task)
	return task, nil
}

func TestTaskConsumer_HandleMessage_Success(t *testing.T) {
	creator := &fakeCreator{}
	consumer := NewTaskConsumer(creator)

	msg := TaskCreateMessage{
		Title:       "Task via event",
		Description: "Created asynchronously",
	}

	task, err := consumer.HandleMessage(context.Background(), msg)
	if err != nil {
		t.Fatalf("HandleMessage() error = %v", err)
	}
	if task.Title != "Task via event" {
		t.Errorf("task.Title = %q, want 'Task via event'", task.Title)
	}
	if len(creator.created) != 1 {
		t.Fatalf("creator created count = %d, want 1", len(creator.created))
	}
}

func TestTaskConsumer_HandleMessage_CreatorError(t *testing.T) {
	expectedErr := errors.New("creator failed")
	creator := &fakeCreator{err: expectedErr}
	consumer := NewTaskConsumer(creator)

	msg := TaskCreateMessage{Title: "Task"}
	_, err := consumer.HandleMessage(context.Background(), msg)
	if !errors.Is(err, expectedErr) {
		t.Fatalf("HandleMessage() error = %v, want %v", err, expectedErr)
	}
}

func TestTaskConsumer_HandleJSON_Success(t *testing.T) {
	creator := &fakeCreator{}
	consumer := NewTaskConsumer(creator)

	rawJSON := []byte(`{"title":"Task from JSON","description":"JSON body"}`)
	task, err := consumer.HandleJSON(context.Background(), rawJSON)
	if err != nil {
		t.Fatalf("HandleJSON() error = %v", err)
	}
	if task.Title != "Task from JSON" {
		t.Errorf("task.Title = %q, want 'Task from JSON'", task.Title)
	}
}

func TestTaskConsumer_HandleJSON_InvalidJSON(t *testing.T) {
	creator := &fakeCreator{}
	consumer := NewTaskConsumer(creator)

	rawJSON := []byte(`{invalid-json`)
	_, err := consumer.HandleJSON(context.Background(), rawJSON)
	if err == nil {
		t.Fatal("HandleJSON() expected error for invalid JSON, got nil")
	}
}

func TestTaskConsumer_Start_ProcessesChannelAndStops(t *testing.T) {
	creator := &fakeCreator{}
	consumer := NewTaskConsumer(creator)

	ch := make(chan TaskCreateMessage, 5)
	ch <- TaskCreateMessage{Title: "Task 1"}
	ch <- TaskCreateMessage{Title: "Task 2"}

	ctx, cancel := context.WithCancel(context.Background())

	errCh := make(chan error, 1)
	go func() {
		errCh <- consumer.Start(ctx, ch)
	}()

	// Allow consumer to process
	time.Sleep(50 * time.Millisecond)
	cancel()

	err := <-errCh
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Start() error = %v, want context.Canceled", err)
	}

	creator.mu.Lock()
	count := len(creator.created)
	creator.mu.Unlock()

	if count != 2 {
		t.Errorf("processed message count = %d, want 2", count)
	}
}
