package audit

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// Mock audit log lister
type MockAuditLogLister struct {
	mock.Mock
}

func (m *MockAuditLogLister) ListAuditLogs(ctx context.Context, entityName string, entityID domain.ID) ([]domain.AuditLog, error) {
	args := m.Called(ctx, entityName, entityID)
	return args.Get(0).([]domain.AuditLog), args.Error(1)
}

// AuditHandlerTestSuite tests the audit log HTTP handlers.
type AuditHandlerTestSuite struct {
	suite.Suite
	handler    *Handler
	echo       *echo.Echo
	mockLister *MockAuditLogLister
}

func (s *AuditHandlerTestSuite) SetupTest() {
	s.mockLister = &MockAuditLogLister{}
	s.handler = NewHandler(s.mockLister)

	s.echo = echo.New()
	g := s.echo.Group("/v1/audit-logs")
	s.handler.RegisterRoutes(g)
}

func (s *AuditHandlerTestSuite) TearDownTest() {
	s.echo = nil
	s.handler = nil
}

func (s *AuditHandlerTestSuite) Test_List_Returns200() {
	now := time.Now()
	logs := []domain.AuditLog{
		{
			ID:         "log-1",
			EntityName: "task",
			EntityID:   "task-1",
			Action:     "created",
			Payload:    `{"title":"Test Task"}`,
			CreatedAt:  now,
		},
		{
			ID:         "log-2",
			EntityName: "task",
			EntityID:   "task-1",
			Action:     "updated",
			Payload:    `{"status":"in_progress"}`,
			CreatedAt:  now,
		},
	}

	s.mockLister.On("ListAuditLogs", mock.Anything, "", domain.ID("")).
		Return(logs, nil)

	req := httptest.NewRequest(http.MethodGet, "/v1/audit-logs", nil)
	rec := httptest.NewRecorder()

	c := s.echo.NewContext(req, rec)
	c.SetPath("/v1/audit-logs")

	err := s.handler.list(c)

	s.NoError(err)
	s.Equal(http.StatusOK, rec.Code)

	var response listAuditLogsResponse
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	s.NoError(err)
	s.Len(response.AuditLogs, 2)
	s.Equal("log-1", response.AuditLogs[0].ID)
	s.Equal("task", response.AuditLogs[0].EntityName)

	s.mockLister.AssertExpectations(s.T())
}

func (s *AuditHandlerTestSuite) Test_List_WithEntityNameFilter_Returns200() {
	now := time.Now()
	logs := []domain.AuditLog{
		{
			ID:         "log-1",
			EntityName: "task",
			EntityID:   "task-1",
			Action:     "created",
			Payload:    `{"title":"Test"}`,
			CreatedAt:  now,
		},
	}

	s.mockLister.On("ListAuditLogs", mock.Anything, "task", domain.ID("")).
		Return(logs, nil)

	req := httptest.NewRequest(http.MethodGet, "/v1/audit-logs?entity_name=task", nil)
	rec := httptest.NewRecorder()

	c := s.echo.NewContext(req, rec)
	c.SetPath("/v1/audit-logs")

	err := s.handler.list(c)

	s.NoError(err)
	s.Equal(http.StatusOK, rec.Code)

	var response listAuditLogsResponse
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	s.NoError(err)
	s.Len(response.AuditLogs, 1)

	s.mockLister.AssertExpectations(s.T())
}

func (s *AuditHandlerTestSuite) Test_List_WithEntityIDFilter_Returns200() {
	now := time.Now()
	logs := []domain.AuditLog{
		{
			ID:         "log-1",
			EntityName: "task",
			EntityID:   "task-1",
			Action:     "created",
			Payload:    `{"title":"Test"}`,
			CreatedAt:  now,
		},
	}

	s.mockLister.On("ListAuditLogs", mock.Anything, "", domain.ID("task-1")).
		Return(logs, nil)

	req := httptest.NewRequest(http.MethodGet, "/v1/audit-logs?entity_id=task-1", nil)
	rec := httptest.NewRecorder()

	c := s.echo.NewContext(req, rec)
	c.SetPath("/v1/audit-logs")

	err := s.handler.list(c)

	s.NoError(err)
	s.Equal(http.StatusOK, rec.Code)

	var response listAuditLogsResponse
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	s.NoError(err)
	s.Len(response.AuditLogs, 1)

	s.mockLister.AssertExpectations(s.T())
}

func (s *AuditHandlerTestSuite) Test_List_WithBothFilters_Returns200() {
	now := time.Now()
	logs := []domain.AuditLog{
		{
			ID:         "log-1",
			EntityName: "task",
			EntityID:   "task-1",
			Action:     "created",
			Payload:    `{"title":"Test"}`,
			CreatedAt:  now,
		},
	}

	s.mockLister.On("ListAuditLogs", mock.Anything, "task", domain.ID("task-1")).
		Return(logs, nil)

	req := httptest.NewRequest(http.MethodGet, "/v1/audit-logs?entity_name=task&entity_id=task-1", nil)
	rec := httptest.NewRecorder()

	c := s.echo.NewContext(req, rec)
	c.SetPath("/v1/audit-logs")

	err := s.handler.list(c)

	s.NoError(err)
	s.Equal(http.StatusOK, rec.Code)

	var response listAuditLogsResponse
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	s.NoError(err)
	s.Len(response.AuditLogs, 1)

	s.mockLister.AssertExpectations(s.T())
}

func (s *AuditHandlerTestSuite) Test_List_EmptyResults_Returns200() {
	s.mockLister.On("ListAuditLogs", mock.Anything, "", domain.ID("")).
		Return([]domain.AuditLog{}, nil)

	req := httptest.NewRequest(http.MethodGet, "/v1/audit-logs", nil)
	rec := httptest.NewRecorder()

	c := s.echo.NewContext(req, rec)
	c.SetPath("/v1/audit-logs")

	err := s.handler.list(c)

	s.NoError(err)
	s.Equal(http.StatusOK, rec.Code)

	var response listAuditLogsResponse
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	s.NoError(err)
	s.Len(response.AuditLogs, 0)

	s.mockLister.AssertExpectations(s.T())
}

func (s *AuditHandlerTestSuite) Test_List_WithDomainError_ReturnsError() {
	s.mockLister.On("ListAuditLogs", mock.Anything, "", domain.ID("")).
		Return([]domain.AuditLog{}, errors.New("database error"))

	req := httptest.NewRequest(http.MethodGet, "/v1/audit-logs", nil)
	rec := httptest.NewRecorder()

	c := s.echo.NewContext(req, rec)
	c.SetPath("/v1/audit-logs")

	err := s.handler.list(c)

	s.Error(err)
	s.Contains(err.Error(), "database error")

	s.mockLister.AssertExpectations(s.T())
}

func (s *AuditHandlerTestSuite) Test_RegisterRoutes_RegistersRoutes() {
	// Test that routes are properly registered
	routes := s.echo.Routes()

	routePaths := make(map[string]bool)
	for _, route := range routes {
		routePaths[route.Method+":"+route.Path] = true
	}

	s.True(routePaths["GET:/v1/audit-logs"], "GET /v1/audit-logs should be registered")
}

func (s *AuditHandlerTestSuite) Test_NewHandler_CreatesHandler() {
	lister := &MockAuditLogLister{}
	handler := NewHandler(lister)

	s.NotNil(handler)
	s.Equal(lister, handler.lister)
}

func (s *AuditHandlerTestSuite) Test_AuditLogResponse_CreatesCorrectStructure() {
	now := time.Now()
	log := domain.AuditLog{
		ID:         "log-1",
		EntityName: "task",
		EntityID:   "task-1",
		Action:     "created",
		Payload:    `{"title":"Test"}`,
		CreatedAt:  now,
	}

	response := newAuditLogResponse(log)

	s.Equal("log-1", response.ID)
	s.Equal("task", response.EntityName)
	s.Equal("task-1", response.EntityID)
	s.Equal("created", response.Action)
	s.Equal(`{"title":"Test"}`, response.Payload)
	s.Equal(now, response.CreatedAt)
}

func TestAuditHandlerTestSuite(t *testing.T) {
	suite.Run(t, new(AuditHandlerTestSuite))
}
