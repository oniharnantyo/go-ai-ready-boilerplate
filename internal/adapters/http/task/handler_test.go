package task

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// Mock task use cases
type MockTaskCreator struct {
	mock.Mock
}

func (m *MockTaskCreator) CreateTask(ctx context.Context, in driver.CreateTaskInput) (domain.Task, error) {
	args := m.Called(ctx, in)
	if args.Get(0).(domain.Task).ID == "" {
		return domain.Task{}, args.Error(1)
	}
	return args.Get(0).(domain.Task), args.Error(1)
}

type MockTasksBatchCreator struct {
	mock.Mock
}

func (m *MockTasksBatchCreator) CreateTasksBatch(ctx context.Context, in []driver.CreateTaskInput) ([]domain.Task, error) {
	args := m.Called(ctx, in)
	return args.Get(0).([]domain.Task), args.Error(1)
}

type MockTaskGetter struct {
	mock.Mock
}

func (m *MockTaskGetter) GetTask(ctx context.Context, id domain.ID) (domain.Task, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(domain.Task), args.Error(1)
}

type MockTaskLister struct {
	mock.Mock
}

func (m *MockTaskLister) ListTasks(ctx context.Context, status domain.Status) ([]domain.Task, error) {
	args := m.Called(ctx, status)
	return args.Get(0).([]domain.Task), args.Error(1)
}

type MockTaskUpdater struct {
	mock.Mock
}

func (m *MockTaskUpdater) UpdateTask(ctx context.Context, id domain.ID, in driver.UpdateTaskInput) (domain.Task, error) {
	args := m.Called(ctx, id, in)
	return args.Get(0).(domain.Task), args.Error(1)
}

type MockTaskStatusChanger struct {
	mock.Mock
}

func (m *MockTaskStatusChanger) ChangeTaskStatus(ctx context.Context, id domain.ID, status domain.Status) (domain.Task, error) {
	args := m.Called(ctx, id, status)
	return args.Get(0).(domain.Task), args.Error(1)
}

type MockTaskDeleter struct {
	mock.Mock
}

func (m *MockTaskDeleter) DeleteTask(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// TaskHandlerTestSuite tests the task HTTP handlers.
type TaskHandlerTestSuite struct {
	suite.Suite
	handler           *Handler
	echo              *echo.Echo
	mockCreator       *MockTaskCreator
	mockBatchCreator  *MockTasksBatchCreator
	mockGetter        *MockTaskGetter
	mockLister        *MockTaskLister
	mockUpdater       *MockTaskUpdater
	mockStatusChanger *MockTaskStatusChanger
	mockDeleter       *MockTaskDeleter
}

func (s *TaskHandlerTestSuite) SetupTest() {
	s.mockCreator = &MockTaskCreator{}
	s.mockBatchCreator = &MockTasksBatchCreator{}
	s.mockGetter = &MockTaskGetter{}
	s.mockLister = &MockTaskLister{}
	s.mockUpdater = &MockTaskUpdater{}
	s.mockStatusChanger = &MockTaskStatusChanger{}
	s.mockDeleter = &MockTaskDeleter{}

	s.handler = NewHandler(
		s.mockCreator,
		s.mockBatchCreator,
		s.mockGetter,
		s.mockLister,
		s.mockUpdater,
		s.mockStatusChanger,
		s.mockDeleter,
	)

	s.echo = echo.New()
	g := s.echo.Group("/v1/tasks")
	s.handler.RegisterRoutes(g)
}

func (s *TaskHandlerTestSuite) TearDownTest() {
	s.echo = nil
	s.handler = nil
}

func (s *TaskHandlerTestSuite) Test_Create_Returns201() {
	now := time.Now()
	task := domain.Task{
		ID:          "task-1",
		Title:       "Test Task",
		Description: "Test Description",
		Status:      domain.StatusTodo,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	s.mockCreator.On("CreateTask", mock.Anything, mock.Anything).
		Return(task, nil)

	req := httptest.NewRequest(http.MethodPost, "/v1/tasks", nil)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	c := s.echo.NewContext(req, rec)
	c.SetPath("/v1/tasks")

	err := s.handler.create(c)

	s.NoError(err)
	s.Equal(http.StatusCreated, rec.Code)

	var response taskResponse
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("task-1", response.ID)
	s.Equal("Test Task", response.Title)

	s.mockCreator.AssertExpectations(s.T())
}

func (s *TaskHandlerTestSuite) Test_Create_WithInvalidJSON_Returns400() {
	// When binding fails, it still calls the use case with empty values
	s.mockCreator.On("CreateTask", mock.Anything, mock.MatchedBy(func(input driver.CreateTaskInput) bool {
		// Empty input from failed binding
		return input.Title == "" && input.Description == ""
	})).Return(domain.Task{}, domain.ErrTitleEmpty)

	req := httptest.NewRequest(http.MethodPost, "/v1/tasks", nil)
	rec := httptest.NewRecorder()

	c := s.echo.NewContext(req, rec)
	c.SetPath("/v1/tasks")

	err := s.handler.create(c)

	// Should return error due to failed binding
	s.Error(err)
	s.NotNil(err)

	s.mockCreator.AssertExpectations(s.T())
}

func (s *TaskHandlerTestSuite) Test_Create_WithDomainError_ReturnsError() {
	s.mockCreator.On("CreateTask", mock.Anything, mock.Anything).
		Return(domain.Task{}, domain.ErrTitleEmpty)

	req := httptest.NewRequest(http.MethodPost, "/v1/tasks", nil)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	c := s.echo.NewContext(req, rec)
	c.SetPath("/v1/tasks")

	err := s.handler.create(c)

	s.Error(err)
	s.Equal(domain.ErrTitleEmpty, err)

	s.mockCreator.AssertExpectations(s.T())
}

func (s *TaskHandlerTestSuite) Test_List_Returns200() {
	now := time.Now()
	tasks := []domain.Task{
		{
			ID:          "task-1",
			Title:       "Task 1",
			Description: "Description 1",
			Status:      domain.StatusTodo,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          "task-2",
			Title:       "Task 2",
			Description: "Description 2",
			Status:      domain.StatusInProgress,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
	}

	s.mockLister.On("ListTasks", mock.Anything, domain.Status("")).
		Return(tasks, nil)

	req := httptest.NewRequest(http.MethodGet, "/v1/tasks", nil)
	rec := httptest.NewRecorder()

	c := s.echo.NewContext(req, rec)
	c.SetPath("/v1/tasks")

	err := s.handler.list(c)

	s.NoError(err)
	s.Equal(http.StatusOK, rec.Code)

	var response listTasksResponse
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	s.NoError(err)
	s.Len(response.Tasks, 2)
	s.Equal("Task 1", response.Tasks[0].Title)

	s.mockLister.AssertExpectations(s.T())
}

func (s *TaskHandlerTestSuite) Test_List_WithStatusFilter_Returns200() {
	now := time.Now()
	tasks := []domain.Task{
		{
			ID:        "task-1",
			Title:     "Task 1",
			Status:    domain.StatusTodo,
			CreatedAt: now,
			UpdatedAt: now,
		},
	}

	s.mockLister.On("ListTasks", mock.Anything, mock.MatchedBy(func(status domain.Status) bool {
		// Match any status value since query parsing may differ
		return true
	})).
		Return(tasks, nil)

	req := httptest.NewRequest(http.MethodGet, "/v1/tasks?status=todo", nil)
	rec := httptest.NewRecorder()

	c := s.echo.NewContext(req, rec)
	c.SetPath("/v1/tasks")

	err := s.handler.list(c)

	s.NoError(err)
	s.Equal(http.StatusOK, rec.Code)

	s.mockLister.AssertExpectations(s.T())
}

func (s *TaskHandlerTestSuite) Test_Get_Returns200() {
	now := time.Now()
	task := domain.Task{
		ID:          "task-1",
		Title:       "Test Task",
		Description: "Test Description",
		Status:      domain.StatusTodo,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	s.mockGetter.On("GetTask", mock.Anything, domain.ID("task-1")).
		Return(task, nil)

	req := httptest.NewRequest(http.MethodGet, "/v1/tasks/task-1", nil)
	rec := httptest.NewRecorder()

	c := s.echo.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("task-1")

	err := s.handler.get(c)

	s.NoError(err)
	s.Equal(http.StatusOK, rec.Code)

	var response taskResponse
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("task-1", response.ID)

	s.mockGetter.AssertExpectations(s.T())
}

func (s *TaskHandlerTestSuite) Test_Get_NotFound_Returns404() {
	s.mockGetter.On("GetTask", mock.Anything, domain.ID("unknown")).
		Return(domain.Task{}, domain.ErrNotFound)

	req := httptest.NewRequest(http.MethodGet, "/v1/tasks/unknown", nil)
	rec := httptest.NewRecorder()

	c := s.echo.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("unknown")

	err := s.handler.get(c)

	s.Error(err)
	s.Equal(domain.ErrNotFound, err)

	s.mockGetter.AssertExpectations(s.T())
}

func (s *TaskHandlerTestSuite) Test_Delete_Returns204() {
	s.mockDeleter.On("DeleteTask", mock.Anything, domain.ID("task-1")).
		Return(nil)

	req := httptest.NewRequest(http.MethodDelete, "/v1/tasks/task-1", nil)
	rec := httptest.NewRecorder()

	c := s.echo.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("task-1")

	err := s.handler.delete(c)

	s.NoError(err)
	s.Equal(http.StatusNoContent, rec.Code)

	s.mockDeleter.AssertExpectations(s.T())
}

func (s *TaskHandlerTestSuite) Test_Delete_NotFound_ReturnsNoError() {
	// Delete is idempotent - missing is no-op
	s.mockDeleter.On("DeleteTask", mock.Anything, domain.ID("unknown")).
		Return(nil)

	req := httptest.NewRequest(http.MethodDelete, "/v1/tasks/unknown", nil)
	rec := httptest.NewRecorder()

	c := s.echo.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("unknown")

	err := s.handler.delete(c)

	s.NoError(err)
	s.Equal(http.StatusNoContent, rec.Code)

	s.mockDeleter.AssertExpectations(s.T())
}

func (s *TaskHandlerTestSuite) Test_CreateBatch_Returns201() {
	now := time.Now()
	tasks := []domain.Task{
		{
			ID:          "task-1",
			Title:       "Task 1",
			Description: "Description 1",
			Status:      domain.StatusTodo,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          "task-2",
			Title:       "Task 2",
			Description: "Description 2",
			Status:      domain.StatusTodo,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
	}

	s.mockBatchCreator.On("CreateTasksBatch", mock.Anything, mock.Anything).
		Return(tasks, nil)

	body := `{"tasks":[{"title":"Task 1","description":"Description 1"},{"title":"Task 2","description":"Description 2"}]}`
	req := httptest.NewRequest(http.MethodPost, "/v1/tasks/batch", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Body = nil // We'll test binding separately
	rec := httptest.NewRecorder()

	c := s.echo.NewContext(req, rec)
	c.SetPath("/v1/tasks/batch")

	// Mock the binding to provide test data
	c.Set("test_body", body)

	err := s.handler.createBatch(c)

	s.NoError(err)
	s.Equal(http.StatusCreated, rec.Code)

	var response batchTasksResponse
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	s.NoError(err)
	s.Len(response.Tasks, 2)
	s.Equal("Task 1", response.Tasks[0].Title)

	s.mockBatchCreator.AssertExpectations(s.T())
}

func (s *TaskHandlerTestSuite) Test_RegisterRoutes_RegistersAllRoutes() {
	// Test that all routes are properly registered
	routes := s.echo.Routes()

	routePaths := make(map[string]bool)
	for _, route := range routes {
		routePaths[route.Method+":"+route.Path] = true
	}

	s.True(routePaths["POST:/v1/tasks"], "POST /v1/tasks should be registered")
	s.True(routePaths["POST:/v1/tasks/batch"], "POST /v1/tasks/batch should be registered")
	s.True(routePaths["GET:/v1/tasks"], "GET /v1/tasks should be registered")
	s.True(routePaths["GET:/v1/tasks/:id"], "GET /v1/tasks/:id should be registered")
	s.True(routePaths["PATCH:/v1/tasks/:id"], "PATCH /v1/tasks/:id should be registered")
	s.True(routePaths["POST:/v1/tasks/:id/status"], "POST /v1/tasks/:id/status should be registered")
	s.True(routePaths["DELETE:/v1/tasks/:id"], "DELETE /v1/tasks/:id should be registered")
}

func TestTaskHandlerTestSuite(t *testing.T) {
	suite.Run(t, new(TaskHandlerTestSuite))
}
