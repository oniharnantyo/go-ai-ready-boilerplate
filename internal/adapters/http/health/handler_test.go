package health

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/suite"
)

// mockPinger is a test implementation of the Pinger interface.
type mockPinger struct {
	shouldFail bool
	delay      time.Duration
}

func (m *mockPinger) Ping(ctx context.Context) error {
	// Always check context first
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if m.delay > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(m.delay):
			// Continue
		}
	}
	if m.shouldFail {
		return errors.New("ping failed")
	}
	return nil
}

// HealthHandlerTestSuite tests the health endpoint handler.
type HealthHandlerTestSuite struct {
	suite.Suite
	handler *Handler
	echo    *echo.Echo
	pinger  *mockPinger
}

func (s *HealthHandlerTestSuite) SetupTest() {
	s.pinger = &mockPinger{}
	pingers := map[string]Pinger{"test": s.pinger}
	s.handler = NewHandler(pingers)
	s.echo = echo.New()
	s.handler.RegisterRoutes(s.echo)
}

func (s *HealthHandlerTestSuite) TearDownTest() {
	s.echo = nil
	s.handler = nil
	s.pinger = nil
}

func (s *HealthHandlerTestSuite) Test_Healthz_ReturnsOK() {
	// Make request to healthz endpoint
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	s.echo.ServeHTTP(rec, req)

	// Verify response
	s.Equal(http.StatusOK, rec.Code)
	s.Contains(rec.Body.String(), `"status":"ok"`)
	s.Contains(rec.Body.String(), `"time":`)
}

func (s *HealthHandlerTestSuite) Test_Healthz_ReturnsRFC3339Time() {
	// Make request to healthz endpoint
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	s.echo.ServeHTTP(rec, req)

	// Verify response contains valid RFC3339 time
	body := rec.Body.String()
	s.Contains(body, `"time":"`)
	s.Contains(body, "T") // RFC3339 format includes T separator
}

func (s *HealthHandlerTestSuite) Test_Healthz_AlwaysReturnsOK() {
	// Even when pinger fails, healthz should return OK
	s.pinger.shouldFail = true

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	s.echo.ServeHTTP(rec, req)

	s.Equal(http.StatusOK, rec.Code)
	s.Contains(rec.Body.String(), `"status":"ok"`)
}

func (s *HealthHandlerTestSuite) Test_Readyz_ReturnsReadyWhenPingerSucceeds() {
	// Make request to readyz endpoint
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	s.echo.ServeHTTP(rec, req)

	// Verify response
	s.Equal(http.StatusOK, rec.Code)
	s.Contains(rec.Body.String(), `"status":"ready"`)
}

func (s *HealthHandlerTestSuite) Test_Readyz_ReturnsServiceUnavailableWhenPingerFails() {
	// Configure pinger to fail
	s.pinger.shouldFail = true

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	s.echo.ServeHTTP(rec, req)

	// Verify response - should include named failure
	s.Equal(http.StatusServiceUnavailable, rec.Code)
	s.Contains(rec.Body.String(), "test:")
	s.Contains(rec.Body.String(), "ping failed")
}

func (s *HealthHandlerTestSuite) Test_Readyz_RespectsContextTimeout() {
	// Configure pinger with delay longer than the handler timeout
	s.pinger.delay = 3 * time.Second

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()

	// The handler has a 2-second timeout, so this should fail
	start := time.Now()
	s.echo.ServeHTTP(rec, req)
	elapsed := time.Since(start)

	// Should timeout and return error
	s.Equal(http.StatusServiceUnavailable, rec.Code)
	s.Less(elapsed, 3*time.Second, "should timeout before pinger delay completes")
}

func (s *HealthHandlerTestSuite) Test_Readyz_HandlesContextCancellation() {
	// Create a context that's already cancelled
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	s.echo.ServeHTTP(rec, req)

	// Should return error due to cancelled context
	s.Equal(http.StatusServiceUnavailable, rec.Code)
}

func (s *HealthHandlerTestSuite) Test_RegisterRoutes_RegistersBothEndpoints() {
	// Create a fresh echo instance to test registration
	freshEcho := echo.New()
	pingers := map[string]Pinger{"test": s.pinger}
	freshHandler := NewHandler(pingers)
	freshHandler.RegisterRoutes(freshEcho)

	// Test both routes are registered
	req1 := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec1 := httptest.NewRecorder()
	freshEcho.ServeHTTP(rec1, req1)
	s.Equal(http.StatusOK, rec1.Code)

	req2 := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec2 := httptest.NewRecorder()
	freshEcho.ServeHTTP(rec2, req2)
	s.Equal(http.StatusOK, rec2.Code)
}

func (s *HealthHandlerTestSuite) Test_NewHandler_ReturnsValidHandler() {
	// Test constructor
	pinger := &mockPinger{}
	pingers := map[string]Pinger{"test": pinger}
	handler := NewHandler(pingers)

	s.NotNil(handler)
	s.NotNil(handler.pingers)
	s.Equal(1, len(handler.pingers))
	s.Equal(pinger, handler.pingers["test"])
}

func TestHealthHandlerTestSuite(t *testing.T) {
	suite.Run(t, new(HealthHandlerTestSuite))
}
