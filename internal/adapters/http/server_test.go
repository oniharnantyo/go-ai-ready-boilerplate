package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/http/audit"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/http/health"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/http/task"
	driverAudit "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/audit"
	driverTask "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// fakeDriver is a hand-written driver-port fake used by HTTP tests.
// It applies the real domain rules but lives entirely in this package:
// no use cases and no driven adapters are involved (rules/04).
type fakeDriver struct {
	mu    sync.Mutex
	tasks map[domain.ID]domain.Task
	next  int
}

var (
	_ driverTask.TaskCreator       = (*fakeDriver)(nil)
	_ driverTask.TasksBatchCreator = (*fakeDriver)(nil)
	_ driverTask.TaskGetter        = (*fakeDriver)(nil)
	_ driverTask.TaskLister        = (*fakeDriver)(nil)
	_ driverTask.TaskUpdater       = (*fakeDriver)(nil)
	_ driverTask.TaskStatusChanger = (*fakeDriver)(nil)
	_ driverTask.TaskDeleter       = (*fakeDriver)(nil)
	_ driverAudit.AuditLogLister   = (*fakeDriver)(nil)
)

func newFakeDriver() *fakeDriver {
	return &fakeDriver{tasks: map[domain.ID]domain.Task{}}
}

func (f *fakeDriver) CreateTask(_ context.Context, in driverTask.CreateTaskInput) (domain.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.next++
	id := domain.ID(string(rune('a' + f.next - 1)))
	t, err := domain.New(id, in.Title, in.Description, in.DueAt, time.Now())
	if err != nil {
		return domain.Task{}, err
	}
	f.tasks[id] = t
	return t, nil
}

func (f *fakeDriver) CreateTasksBatch(_ context.Context, in []driverTask.CreateTaskInput) ([]domain.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []domain.Task
	for _, item := range in {
		f.next++
		id := domain.ID(string(rune('a' + f.next - 1)))
		t, err := domain.New(id, item.Title, item.Description, item.DueAt, time.Now())
		if err != nil {
			return nil, err
		}
		f.tasks[id] = t
		out = append(out, t)
	}
	return out, nil
}

func (f *fakeDriver) GetTask(_ context.Context, id domain.ID) (domain.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.tasks[id]
	if !ok {
		return domain.Task{}, domain.ErrNotFound
	}
	return t, nil
}

func (f *fakeDriver) ListTasks(_ context.Context, status domain.Status) ([]domain.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []domain.Task
	for _, t := range f.tasks {
		if status == "" || t.Status == status {
			out = append(out, t)
		}
	}
	return out, nil
}

func (f *fakeDriver) UpdateTask(_ context.Context, id domain.ID, in driverTask.UpdateTaskInput) (domain.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.tasks[id]
	if !ok {
		return domain.Task{}, domain.ErrNotFound
	}
	title, description := t.Title, t.Description
	dueAt := t.DueAt
	if in.Title != nil {
		title = *in.Title
	}
	if in.Description != nil {
		description = *in.Description
	}
	if in.DueAt != nil {
		dueAt = in.DueAt
	}
	if err := t.Update(title, description, dueAt, time.Now()); err != nil {
		return domain.Task{}, err
	}
	f.tasks[id] = t
	return t, nil
}

func (f *fakeDriver) ChangeTaskStatus(_ context.Context, id domain.ID, status domain.Status) (domain.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.tasks[id]
	if !ok {
		return domain.Task{}, domain.ErrNotFound
	}
	if err := t.ChangeStatus(status, time.Now()); err != nil {
		return domain.Task{}, err
	}
	f.tasks[id] = t
	return t, nil
}

func (f *fakeDriver) DeleteTask(_ context.Context, id domain.ID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.tasks, id)
	return nil
}

func (f *fakeDriver) ListAuditLogs(_ context.Context, _ string, _ domain.ID) ([]domain.AuditLog, error) {
	return []domain.AuditLog{}, nil
}

func (f *fakeDriver) Ping(context.Context) error { return nil }

// newTestServer builds the fully-wired echo server with a fake driver:
// the same in-package fake implements every granular task port.
func newTestServer(t *testing.T) *echo.Echo {
	t.Helper()
	fake := newFakeDriver()
	pingers := map[string]health.Pinger{"fake": fake}
	return NewServer(
		task.NewHandler(fake, fake, fake, fake, fake, fake, fake),
		audit.NewHandler(fake),
		health.NewHandler(pingers),
		"*",
	).Handler()
}

// doJSON performs a request against the echo server and decodes the body.
func doJSON(t *testing.T, e *echo.Echo, method, path, body string) (*http.Response, map[string]any) {
	t.Helper()
	var reqBody *bytes.Reader
	if body == "" {
		reqBody = bytes.NewReader(nil)
	} else {
		reqBody = bytes.NewReader([]byte(body))
	}
	req := httptest.NewRequest(method, path, reqBody)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	var payload map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&payload)
	return rec.Result(), payload
}

func TestCreateTask_ReturnsCreated(t *testing.T) {
	e := newTestServer(t)
	resp, payload := doJSON(t, e, http.MethodPost, "/v1/tasks",
		`{"title":"buy milk","description":"2L","due_at":null}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, body = %v", resp.StatusCode, payload)
	}
	if payload["title"] != "buy milk" || payload["status"] != "TODO" {
		t.Errorf("payload = %v", payload)
	}
}

func TestCreateTasksBatch_ReturnsCreated(t *testing.T) {
	e := newTestServer(t)
	resp, payload := doJSON(t, e, http.MethodPost, "/v1/tasks/batch",
		`{"tasks":[{"title":"task 1"},{"title":"task 2"}]}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, body = %v", resp.StatusCode, payload)
	}
	tasks, ok := payload["tasks"].([]any)
	if !ok || len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %v", payload["tasks"])
	}
}

func TestCreateTask_InvalidTitle_422(t *testing.T) {
	e := newTestServer(t)
	resp, payload := doJSON(t, e, http.MethodPost, "/v1/tasks", `{"title":""}`)
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, body = %v", resp.StatusCode, payload)
	}
	if code := payload["error"].(map[string]any)["code"]; code != "task_invalid" {
		t.Errorf("code = %v", code)
	}
}

func TestCreateTask_BadJSON_400(t *testing.T) {
	e := newTestServer(t)
	resp, payload := doJSON(t, e, http.MethodPost, "/v1/tasks", `{"title":`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if code := payload["error"].(map[string]any)["code"]; code != "invalid_request" {
		t.Errorf("code = %v", code)
	}
}

func TestChangeStatus_IllegalTransition_409(t *testing.T) {
	e := newTestServer(t)
	doJSON(t, e, http.MethodPost, "/v1/tasks", `{"title":"t"}`)
	// Move to DONE, then try to reopen: DONE->IN_PROGRESS is illegal.
	doJSON(t, e, http.MethodPost, "/v1/tasks/a/status", `{"status":"DONE"}`)
	resp, payload := doJSON(t, e, http.MethodPost, "/v1/tasks/a/status", `{"status":"IN_PROGRESS"}`)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("status = %d, body = %v", resp.StatusCode, payload)
	}
	if code := payload["error"].(map[string]any)["code"]; code != "invalid_status_transition" {
		t.Errorf("code = %v", code)
	}
}

func TestUpdate_404_OnMissing(t *testing.T) {
	e := newTestServer(t)
	resp, _ := doJSON(t, e, http.MethodPatch, "/v1/tasks/missing", `{"title":"x"}`)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestDelete_ThenGet_404(t *testing.T) {
	e := newTestServer(t)
	doJSON(t, e, http.MethodPost, "/v1/tasks", `{"title":"t"}`)
	resp, _ := doJSON(t, e, http.MethodDelete, "/v1/tasks/a", "")
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status = %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, e, http.MethodGet, "/v1/tasks/a", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("get after delete status = %d", resp.StatusCode)
	}
}

func TestHealthAndReady(t *testing.T) {
	e := newTestServer(t)
	for _, path := range []string{"/healthz", "/readyz"} {
		resp, _ := doJSON(t, e, http.MethodGet, path, "")
		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s status = %d", path, resp.StatusCode)
		}
	}
}

func TestUnknownRoute_Envelope404(t *testing.T) {
	e := newTestServer(t)
	resp, payload := doJSON(t, e, http.MethodGet, "/does-not-exist", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if code := payload["error"].(map[string]any)["code"]; code != "not_found" {
		t.Errorf("code = %v", code)
	}
}

func TestListAuditLogs_Returns200(t *testing.T) {
	e := newTestServer(t)
	resp, payload := doJSON(t, e, http.MethodGet, "/v1/audit-logs", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, payload = %v", resp.StatusCode, payload)
	}
	if _, ok := payload["audit_logs"]; !ok {
		t.Errorf("expected audit_logs key in response, got %v", payload)
	}
}
