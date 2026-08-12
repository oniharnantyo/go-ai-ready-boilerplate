package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/stretchr/testify/suite"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/pkg/logger"
)

// mockLogger is a test logger that records log calls.
type mockLogger struct {
	calls []logCall
}

type logCall struct {
	msg  string
	args []interface{}
}

func (m *mockLogger) Info(msg string, args ...interface{}) {
	m.calls = append(m.calls, logCall{msg: msg, args: args})
}

func (m *mockLogger) Error(msg string, args ...interface{}) {
	m.calls = append(m.calls, logCall{msg: msg, args: args})
}

func (m *mockLogger) Debug(msg string, args ...interface{}) {
	m.calls = append(m.calls, logCall{msg: msg, args: args})
}

func (m *mockLogger) Warn(msg string, args ...interface{}) {
	m.calls = append(m.calls, logCall{msg: msg, args: args})
}

func (m *mockLogger) With(args ...interface{}) logger.Logger {
	return m
}

// RequestLoggerTestSuite tests the request logger middleware.
type RequestLoggerTestSuite struct {
	suite.Suite
	mock       *mockLogger
	echo       *echo.Echo
	middleware echo.MiddlewareFunc
}

func (s *RequestLoggerTestSuite) SetupTest() {
	s.mock = &mockLogger{}
	s.middleware = RequestLogger(s.mock)
	s.echo = echo.New()
	s.echo.Use(middleware.RequestID()) // Add RequestID middleware for proper request ID handling
	s.echo.Use(s.middleware)
}

func (s *RequestLoggerTestSuite) TearDownTest() {
	s.echo = nil
	s.mock = nil
}

func (s *RequestLoggerTestSuite) Test_LogsSuccessfulRequest() {
	// Register a test route
	s.echo.GET("/test", func(c echo.Context) error {
		return c.String(http.StatusOK, "test response")
	})

	// Make request
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set(echo.HeaderXRequestID, "test-request-id")
	rec := httptest.NewRecorder()
	s.echo.ServeHTTP(rec, req)

	// Verify response
	s.Equal(http.StatusOK, rec.Code)
	s.Equal("test response", rec.Body.String())

	// Verify log call
	s.Len(s.mock.calls, 1, "should log exactly one request")

	call := s.mock.calls[0]
	s.Equal("http request", call.msg)

	// Extract args into a map for easier verification
	argsMap := make(map[string]interface{})
	for i := 0; i < len(call.args); i += 2 {
		if i+1 < len(call.args) {
			argsMap[call.args[i].(string)] = call.args[i+1]
		}
	}

	s.Equal(http.MethodGet, argsMap["method"])
	s.Equal("/test", argsMap["path"])
	s.Equal(http.StatusOK, argsMap["status"])
	s.Equal("test-request-id", argsMap["request_id"])
	s.IsType(int64(0), argsMap["duration_ms"])
	s.GreaterOrEqual(argsMap["duration_ms"].(int64), int64(0)) // Duration can be 0 for fast requests
}

func (s *RequestLoggerTestSuite) Test_LogsRequestWithErrorResponse() {
	// Register a route that returns an error
	s.echo.GET("/error", func(c echo.Context) error {
		return echo.NewHTTPError(http.StatusBadRequest, "bad request")
	})

	// Make request
	req := httptest.NewRequest(http.MethodGet, "/error", nil)
	req.Header.Set(echo.HeaderXRequestID, "error-request-id")
	rec := httptest.NewRecorder()
	s.echo.ServeHTTP(rec, req)

	// Verify response
	s.Equal(http.StatusBadRequest, rec.Code)

	// Verify log call
	s.Len(s.mock.calls, 1, "should log exactly one request")

	call := s.mock.calls[0]
	s.Equal("http request", call.msg)

	// Extract args
	argsMap := make(map[string]interface{})
	for i := 0; i < len(call.args); i += 2 {
		if i+1 < len(call.args) {
			argsMap[call.args[i].(string)] = call.args[i+1]
		}
	}

	s.Equal(http.StatusBadRequest, argsMap["status"])
	s.Equal("error-request-id", argsMap["request_id"])
}

func (s *RequestLoggerTestSuite) Test_MeasuresRequestDurationAccurately() {
	// Register a route with simulated delay
	s.echo.GET("/slow", func(c echo.Context) error {
		time.Sleep(10 * time.Millisecond)
		return c.String(http.StatusOK, "slow response")
	})

	// Make request
	req := httptest.NewRequest(http.MethodGet, "/slow", nil)
	rec := httptest.NewRecorder()
	s.echo.ServeHTTP(rec, req)

	// Verify duration was logged
	s.Len(s.mock.calls, 1)

	call := s.mock.calls[0]

	argsMap := make(map[string]interface{})
	for i := 0; i < len(call.args); i += 2 {
		if i+1 < len(call.args) {
			argsMap[call.args[i].(string)] = call.args[i+1]
		}
	}

	durationMs, ok := argsMap["duration_ms"].(int64)
	s.True(ok, "duration_ms should be int64")
	s.GreaterOrEqual(durationMs, int64(10), "should measure at least 10ms")
	s.Less(durationMs, int64(100), "should be less than 100ms")
}

func (s *RequestLoggerTestSuite) Test_LogsRequestWithoutRequestID() {
	// Register a test route
	s.echo.GET("/no-id", func(c echo.Context) error {
		return c.String(http.StatusOK, "response")
	})

	// Make request without RequestID header
	req := httptest.NewRequest(http.MethodGet, "/no-id", nil)
	rec := httptest.NewRecorder()
	s.echo.ServeHTTP(rec, req)

	// Verify log call
	s.Len(s.mock.calls, 1)

	call := s.mock.calls[0]

	argsMap := make(map[string]interface{})
	for i := 0; i < len(call.args); i += 2 {
		if i+1 < len(call.args) {
			argsMap[call.args[i].(string)] = call.args[i+1]
		}
	}

	// Echo's RequestID middleware generates an ID if not provided
	requestID, ok := argsMap["request_id"].(string)
	s.True(ok, "request_id should be a string")
	s.NotEmpty(requestID, "request_id should be generated by Echo middleware")
}

func TestRequestLoggerTestSuite(t *testing.T) {
	suite.Run(t, new(RequestLoggerTestSuite))
}
