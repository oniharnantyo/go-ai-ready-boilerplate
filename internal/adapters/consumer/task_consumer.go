// Package consumer provides driver event adapters that consume events and call driver ports.
package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/pkg/logger"
)

// TaskCreateMessage represents the payload of an incoming task-creation event.
type TaskCreateMessage struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	DueAt       *time.Time `json:"due_at"`
}

// TaskConsumer is a driver adapter that receives event messages and invokes driver.TaskCreator.
type TaskConsumer struct {
	creator driver.TaskCreator
}

// NewTaskConsumer creates a new TaskConsumer driver adapter.
func NewTaskConsumer(creator driver.TaskCreator) *TaskConsumer {
	return &TaskConsumer{
		creator: creator,
	}
}

// HandleMessage processes a typed TaskCreateMessage by invoking the driver port.
func (c *TaskConsumer) HandleMessage(ctx context.Context, msg TaskCreateMessage) (domain.Task, error) {
	in := driver.CreateTaskInput{
		Title:       msg.Title,
		Description: msg.Description,
		DueAt:       msg.DueAt,
	}
	task, err := c.creator.CreateTask(ctx, in)
	if err != nil {
		logger.Error("event consumer failed to create task", "error", err, "title", msg.Title)
		return domain.Task{}, fmt.Errorf("create task from event: %w", err)
	}
	logger.Info("task created from event", "id", task.ID, "title", task.Title)
	return task, nil
}

// HandleJSON parses raw JSON event data and processes the message.
func (c *TaskConsumer) HandleJSON(ctx context.Context, data []byte) (domain.Task, error) {
	var msg TaskCreateMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return domain.Task{}, fmt.Errorf("unmarshal task create event: %w", err)
	}
	return c.HandleMessage(ctx, msg)
}

// Start listens to an inbound channel until the context is canceled.
func (c *TaskConsumer) Start(ctx context.Context, ch <-chan TaskCreateMessage) error {
	logger.Info("task event consumer started")
	for {
		select {
		case <-ctx.Done():
			logger.Info("task event consumer stopped")
			return ctx.Err()
		case msg, ok := <-ch:
			if !ok {
				logger.Info("task event channel closed")
				return nil
			}
			if _, err := c.HandleMessage(ctx, msg); err != nil {
				logger.Warn("failed processing event message", "error", err)
			}
		}
	}
}
