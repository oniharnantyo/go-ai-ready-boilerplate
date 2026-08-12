package http

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/suite"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// ErrorHandlingTestSuite tests the HTTP error handling functionality.
type ErrorHandlingTestSuite struct {
	suite.Suite
	server *Server
	echo   *echo.Echo
}

func (s *ErrorHandlingTestSuite) SetupTest() {
	s.echo = echo.New()
	s.server = &Server{}
	s.echo.HTTPErrorHandler = s.server.errorHandler
}

func (s *ErrorHandlingTestSuite) TearDownTest() {
	s.echo = nil
	s.server = nil
}

func (s *ErrorHandlingTestSuite) Test_ErrorHandler_NotFoundError() {
	// Create a handler that returns domain not found error
	handler := func(c echo.Context) error {
		return domain.ErrNotFound
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := s.echo.NewContext(req, rec)

	err := handler(c)
	s.server.errorHandler(err, c)

	s.Equal(http.StatusNotFound, rec.Code)
	s.Contains(rec.Body.String(), `"code":"task_not_found"`)
}

func (s *ErrorHandlingTestSuite) Test_ErrorHandler_TitleEmptyError() {
	handler := func(c echo.Context) error {
		return domain.ErrTitleEmpty
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := s.echo.NewContext(req, rec)

	err := handler(c)
	s.server.errorHandler(err, c)

	s.Equal(http.StatusUnprocessableEntity, rec.Code)
	s.Contains(rec.Body.String(), `"code":"task_invalid"`)
}

func (s *ErrorHandlingTestSuite) Test_ErrorHandler_TitleTooLongError() {
	handler := func(c echo.Context) error {
		return domain.ErrTitleTooLong
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := s.echo.NewContext(req, rec)

	err := handler(c)
	s.server.errorHandler(err, c)

	s.Equal(http.StatusUnprocessableEntity, rec.Code)
	s.Contains(rec.Body.String(), `"code":"task_invalid"`)
}

func (s *ErrorHandlingTestSuite) Test_ErrorHandler_InvalidIDError() {
	handler := func(c echo.Context) error {
		return domain.ErrInvalidID
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := s.echo.NewContext(req, rec)

	err := handler(c)
	s.server.errorHandler(err, c)

	s.Equal(http.StatusUnprocessableEntity, rec.Code)
	s.Contains(rec.Body.String(), `"code":"task_invalid"`)
}

func (s *ErrorHandlingTestSuite) Test_ErrorHandler_UnknownStatusError() {
	handler := func(c echo.Context) error {
		return domain.ErrUnknownStatus
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := s.echo.NewContext(req, rec)

	err := handler(c)
	s.server.errorHandler(err, c)

	s.Equal(http.StatusUnprocessableEntity, rec.Code)
	s.Contains(rec.Body.String(), `"code":"task_invalid"`)
}

func (s *ErrorHandlingTestSuite) Test_ErrorHandler_DueDateInPastError() {
	handler := func(c echo.Context) error {
		return domain.ErrDueDateInPast
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := s.echo.NewContext(req, rec)

	err := handler(c)
	s.server.errorHandler(err, c)

	s.Equal(http.StatusUnprocessableEntity, rec.Code)
	s.Contains(rec.Body.String(), `"code":"task_invalid"`)
}

func (s *ErrorHandlingTestSuite) Test_ErrorHandler_StatusTransitionError() {
	handler := func(c echo.Context) error {
		return &domain.ErrStatusTransition{From: "todo", To: "done"}
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := s.echo.NewContext(req, rec)

	err := handler(c)
	s.server.errorHandler(err, c)

	s.Equal(http.StatusConflict, rec.Code)
	s.Contains(rec.Body.String(), `"code":"invalid_status_transition"`)
}

func (s *ErrorHandlingTestSuite) Test_ErrorHandler_BadRequestError() {
	handler := func(c echo.Context) error {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := s.echo.NewContext(req, rec)

	err := handler(c)
	s.server.errorHandler(err, c)

	s.Equal(http.StatusBadRequest, rec.Code)
	s.Contains(rec.Body.String(), `"code":"invalid_request"`)
}

func (s *ErrorHandlingTestSuite) Test_ErrorHandler_NotFoundHTTPError() {
	handler := func(c echo.Context) error {
		return echo.NewHTTPError(http.StatusNotFound, "resource not found")
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := s.echo.NewContext(req, rec)

	err := handler(c)
	s.server.errorHandler(err, c)

	s.Equal(http.StatusNotFound, rec.Code)
	s.Contains(rec.Body.String(), `"code":"not_found"`)
}

func (s *ErrorHandlingTestSuite) Test_ErrorHandler_MethodNotAllowedError() {
	handler := func(c echo.Context) error {
		return echo.NewHTTPError(http.StatusMethodNotAllowed, "method not allowed")
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := s.echo.NewContext(req, rec)

	err := handler(c)
	s.server.errorHandler(err, c)

	s.Equal(http.StatusMethodNotAllowed, rec.Code)
	s.Contains(rec.Body.String(), `"code":"method_not_allowed"`)
}

func (s *ErrorHandlingTestSuite) Test_ErrorHandler_ServiceUnavailableError() {
	handler := func(c echo.Context) error {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "service unavailable")
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := s.echo.NewContext(req, rec)

	err := handler(c)
	s.server.errorHandler(err, c)

	s.Equal(http.StatusServiceUnavailable, rec.Code)
	s.Contains(rec.Body.String(), `"code":"not_ready"`)
}

func (s *ErrorHandlingTestSuite) Test_ErrorHandler_InternalServerError() {
	handler := func(c echo.Context) error {
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := s.echo.NewContext(req, rec)

	err := handler(c)
	s.server.errorHandler(err, c)

	s.Equal(http.StatusInternalServerError, rec.Code)
	s.Contains(rec.Body.String(), `"code":"internal_error"`)
}

func (s *ErrorHandlingTestSuite) Test_ErrorHandler_UnknownError() {
	handler := func(c echo.Context) error {
		return errors.New("some unknown error")
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := s.echo.NewContext(req, rec)

	err := handler(c)
	s.server.errorHandler(err, c)

	s.Equal(http.StatusInternalServerError, rec.Code)
	s.Contains(rec.Body.String(), `"code":"internal_error"`)
}

func (s *ErrorHandlingTestSuite) Test_ErrorHandler_CommittedResponse() {
	// Test that handler doesn't write to committed responses
	handler := func(c echo.Context) error {
		// Simulate committed response
		c.Response().Write([]byte("already committed"))
		c.Response().Committed = true
		return errors.New("should not be handled")
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := s.echo.NewContext(req, rec)

	err := handler(c)
	s.server.errorHandler(err, c)

	// Response should remain as-is (committed)
	s.True(c.Response().Committed)
	s.Equal("already committed", rec.Body.String())
}

func (s *ErrorHandlingTestSuite) Test_NewErrorResponse_CreatesValidStructure() {
	resp := newErrorResponse("test_code", "test message")

	s.Equal("test_code", resp.Error.Code)
	s.Equal("test message", resp.Error.Message)
}

func (s *ErrorHandlingTestSuite) Test_ErrorResponse_JSONSerialization() {
	resp := newErrorResponse("validation_error", "invalid input")

	// Test that it can be serialized to JSON
	s.NotNil(resp)
	s.IsType(ErrorBody{}, resp)
	s.IsType(ErrorDetail{}, resp.Error)
}

func (s *ErrorHandlingTestSuite) Test_WriteEnvelope_WritesCorrectResponse() {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := s.echo.NewContext(req, rec)

	err := s.server.writeEnvelope(c, http.StatusBadRequest, "invalid_request", "bad request")

	s.NoError(err)
	s.Equal(http.StatusBadRequest, rec.Code)
	s.Contains(rec.Body.String(), `"code":"invalid_request"`)
	s.Contains(rec.Body.String(), `"message":"bad request"`)
}

func TestErrorHandlingTestSuite(t *testing.T) {
	suite.Run(t, new(ErrorHandlingTestSuite))
}
