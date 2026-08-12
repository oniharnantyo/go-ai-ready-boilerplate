package task

import (
	"time"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// createTaskRequest is the body of POST /v1/tasks.
type createTaskRequest struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	DueAt       *time.Time `json:"due_at"`
}

// updateTaskRequest is the body of PATCH /v1/tasks/{id}.
// nil means "leave unchanged"; empty string sets an empty value.
type updateTaskRequest struct {
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	DueAt       *time.Time `json:"due_at"`
}

// updateStatusRequest is the body of POST /v1/tasks/{id}/status.
type updateStatusRequest struct {
	Status domain.Status `json:"status"`
}

// taskResponse is the JSON representation of a task.
type taskResponse struct {
	ID          string        `json:"id"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Status      domain.Status `json:"status"`
	DueAt       *time.Time    `json:"due_at"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

func newTaskResponse(t domain.Task) taskResponse {
	return taskResponse{
		ID:          string(t.ID),
		Title:       t.Title,
		Description: t.Description,
		Status:      t.Status,
		DueAt:       t.DueAt,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}

type listTasksResponse struct {
	Tasks []taskResponse `json:"tasks"`
}

// createTasksBatchRequest is the body of POST /v1/tasks/batch.
type createTasksBatchRequest struct {
	Tasks []createTaskRequest `json:"tasks"`
}

// batchTasksResponse is the JSON representation of batch created tasks.
type batchTasksResponse struct {
	Tasks []taskResponse `json:"tasks"`
}
