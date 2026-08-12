// Package task implements the HTTP handlers of the tasks resource: it
// translates HTTP requests into calls on the task driver ports and
// returns domain errors unchanged, letting the adapter-wide error
// handler (package http) map them onto the uniform envelope.
package task

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// Handler owns the tasks HTTP handlers; each field is the granular
// driver port of the capability the corresponding endpoint calls.
type Handler struct {
	createTask       driver.TaskCreator
	createTasksBatch driver.TasksBatchCreator
	getTask          driver.TaskGetter
	listTasks        driver.TaskLister
	updateTask       driver.TaskUpdater
	changeTaskStatus driver.TaskStatusChanger
	deleteTask       driver.TaskDeleter
}

// NewHandler assembles the tasks handlers around the task driver
// ports. The composition root passes one use case instance per port.
func NewHandler(
	createTask driver.TaskCreator,
	createTasksBatch driver.TasksBatchCreator,
	getTask driver.TaskGetter,
	listTasks driver.TaskLister,
	updateTask driver.TaskUpdater,
	changeTaskStatus driver.TaskStatusChanger,
	deleteTask driver.TaskDeleter,
) *Handler {
	return &Handler{
		createTask:       createTask,
		createTasksBatch: createTasksBatch,
		getTask:          getTask,
		listTasks:        listTasks,
		updateTask:       updateTask,
		changeTaskStatus: changeTaskStatus,
		deleteTask:       deleteTask,
	}
}

// RegisterRoutes wires the tasks routes onto an echo group (usually
// /v1/tasks).
func (h *Handler) RegisterRoutes(g *echo.Group) {
	g.POST("", h.create)
	g.POST("/batch", h.createBatch)
	g.GET("", h.list)
	g.GET("/:id", h.get)
	g.PATCH("/:id", h.update)
	g.POST("/:id/status", h.changeStatus)
	g.DELETE("/:id", h.delete)
}

// createBatch handles POST /v1/tasks/batch.
//
//	@Summary		Create multiple tasks atomically
//	@Description	Create multiple tasks in a single transaction
//	@Tags			tasks
//	@Accept			json
//	@Produce		json
//	@Param			request	body	createTasksBatchRequest	true	"Batch task creation request"
//	@Success		201	{object}	batchTasksResponse
//	@Failure		400	{object}	http.ErrorBody
//	@Failure		422	{object}	http.ErrorBody
//	@Router			/v1/tasks/batch [post]
func (h *Handler) createBatch(c echo.Context) error {
	var req createTasksBatchRequest
	if err := c.Bind(&req); err != nil {
		return badRequest(err)
	}
	inputs := make([]driver.CreateTaskInput, 0, len(req.Tasks))
	for _, item := range req.Tasks {
		inputs = append(inputs, driver.CreateTaskInput{
			Title:       item.Title,
			Description: item.Description,
			DueAt:       item.DueAt,
		})
	}
	created, err := h.createTasksBatch.CreateTasksBatch(c.Request().Context(), inputs)
	if err != nil {
		return err
	}
	resp := batchTasksResponse{Tasks: make([]taskResponse, 0, len(created))}
	for _, t := range created {
		resp.Tasks = append(resp.Tasks, newTaskResponse(t))
	}
	return c.JSON(http.StatusCreated, resp)
}

// create handles POST /v1/tasks.
//
//	@Summary		Create a task
//	@Description	Create a new task with title, description, and optional due date
//	@Tags			tasks
//	@Accept			json
//	@Produce		json
//	@Param			request	body	createTaskRequest	true	"Task creation request"
//	@Success		201	{object}	taskResponse
//	@Failure		400	{object}	http.ErrorBody
//	@Failure		422	{object}	http.ErrorBody
//	@Router			/v1/tasks [post]
func (h *Handler) create(c echo.Context) error {
	var req createTaskRequest
	if err := c.Bind(&req); err != nil {
		return badRequest(err)
	}
	created, err := h.createTask.CreateTask(c.Request().Context(), driver.CreateTaskInput{
		Title:       req.Title,
		Description: req.Description,
		DueAt:       req.DueAt,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, newTaskResponse(created))
}

// list handles GET /v1/tasks?status=...
//
//	@Summary		List tasks
//	@Description	List all tasks, optionally filtered by status
//	@Tags			tasks
//	@Accept			json
//	@Produce		json
//	@Param			status	query	string	false	"Filter by status (TODO, IN_PROGRESS, DONE)"	Enums(TODO, IN_PROGRESS, DONE)
//	@Success		200	{object}	listTasksResponse
//	@Failure		400	{object}	http.ErrorBody
//	@Router			/v1/tasks [get]
func (h *Handler) list(c echo.Context) error {
	items, err := h.listTasks.ListTasks(c.Request().Context(), domain.Status(c.QueryParam("status")))
	if err != nil {
		return err
	}
	resp := listTasksResponse{Tasks: make([]taskResponse, 0, len(items))}
	for _, t := range items {
		resp.Tasks = append(resp.Tasks, newTaskResponse(t))
	}
	return c.JSON(http.StatusOK, resp)
}

// get handles GET /v1/tasks/:id.
//
//	@Summary		Get a task
//	@Description	Get a single task by ID
//	@Tags			tasks
//	@Accept			json
//	@Produce		json
//	@Param			id		path	string	true	"Task ID"
//	@Success		200	{object}	taskResponse
//	@Failure		404	{object}	http.ErrorBody
//	@Router			/v1/tasks/{id} [get]
func (h *Handler) get(c echo.Context) error {
	got, err := h.getTask.GetTask(c.Request().Context(), domain.ID(c.Param("id")))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, newTaskResponse(got))
}

// update handles PATCH /v1/tasks/:id.
//
//	@Summary		Update a task
//	@Description	Partially update a task (nil fields are left unchanged)
//	@Tags			tasks
//	@Accept			json
//	@Produce		json
//	@Param			id		path	string				true	"Task ID"
//	@Param			request	body	updateTaskRequest	true	"Task update request"
//	@Success		200		{object}	taskResponse
//	@Failure		404		{object}	http.ErrorBody
//	@Failure		422		{object}	http.ErrorBody
//	@Router			/v1/tasks/{id} [patch]
func (h *Handler) update(c echo.Context) error {
	var req updateTaskRequest
	if err := c.Bind(&req); err != nil {
		return badRequest(err)
	}
	updated, err := h.updateTask.UpdateTask(c.Request().Context(), domain.ID(c.Param("id")), driver.UpdateTaskInput{
		Title:       req.Title,
		Description: req.Description,
		DueAt:       req.DueAt,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, newTaskResponse(updated))
}

// changeStatus handles POST /v1/tasks/:id/status.
//
//	@Summary		Change task status
//	@Description	Apply a state transition (TODO -> IN_PROGRESS -> DONE; DONE is terminal)
//	@Tags			tasks
//	@Accept			json
//	@Produce		json
//	@Param			id		path	string				true	"Task ID"
//	@Param			request	body	updateStatusRequest	true	"Status change request"
//	@Success		200		{object}	taskResponse
//	@Failure		404		{object}	http.ErrorBody
//	@Failure		409		{object}	http.ErrorBody	"Illegal transition"
//	@Router			/v1/tasks/{id}/status [post]
func (h *Handler) changeStatus(c echo.Context) error {
	var req updateStatusRequest
	if err := c.Bind(&req); err != nil {
		return badRequest(err)
	}
	updated, err := h.changeTaskStatus.ChangeTaskStatus(c.Request().Context(), domain.ID(c.Param("id")), req.Status)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, newTaskResponse(updated))
}

// delete handles DELETE /v1/tasks/:id (204, missing is no-op).
//
//	@Summary		Delete a task
//	@Description	Delete a task by ID (no-op when missing)
//	@Tags			tasks
//	@Accept			json
//	@Produce		json
//	@Param			id	path	string	true	"Task ID"
//	@Success		204
//	@Failure		404	{object}	http.ErrorBody
//	@Router			/v1/tasks/{id} [delete]
func (h *Handler) delete(c echo.Context) error {
	if err := h.deleteTask.DeleteTask(c.Request().Context(), domain.ID(c.Param("id"))); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

// badRequest converts a bind/parse error into a clean 400 HTTPError.
// echo wraps bind errors twice, leaving "code=400, message=..." inside
// the message; cleanHTTPErrorMessage strips that prefix.
func badRequest(err error) *echo.HTTPError {
	var he *echo.HTTPError
	if errors.As(err, &he) {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid JSON body: "+cleanHTTPErrorMessage(he))
	}
	return echo.NewHTTPError(http.StatusBadRequest, "invalid JSON body: "+err.Error())
}

// cleanHTTPErrorMessage extracts the readable message of an HTTPError,
// stripping echo's "code=..., message=" prefixes when present.
func cleanHTTPErrorMessage(he *echo.HTTPError) string {
	msg := fmt.Sprint(he.Message)
	if i := strings.Index(msg, "message="); i >= 0 {
		return msg[i+len("message="):]
	}
	return msg
}
