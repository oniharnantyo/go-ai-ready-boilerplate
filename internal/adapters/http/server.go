package http

import (
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/http/audit"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/http/health"
	requestlog "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/http/middleware"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/adapters/http/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/pkg/logger"

	echoSwagger "github.com/swaggo/echo-swagger"
)

// Server is the HTTP driver adapter root: it owns the echo instance,
// routes, and the middleware stack. Resource handlers live in
// subpackages (health, task, audit, middleware) and are wired in routes.
type Server struct {
	tasks   *task.Handler
	audit   *audit.Handler
	health  *health.Handler
	origins string
}

// NewServer assembles the HTTP driver adapter from its handler
// objects. The composition root builds each handler with the use case
// instances it needs.
func NewServer(
	tasks *task.Handler,
	audit *audit.Handler,
	health *health.Handler,
	allowedOrigins string,
) *Server {
	return &Server{tasks: tasks, audit: audit, health: health, origins: allowedOrigins}
}

// Handler returns the fully-wired echo server (routes + middleware).
func (s *Server) Handler() *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.HTTPErrorHandler = s.errorHandler

	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(s.cors())
	e.Use(requestlog.RequestLogger(logger.GetGlobal()))

	s.routes(e)
	return e
}

// routes registers every route of the service.
func (s *Server) routes(e *echo.Echo) {
	s.health.RegisterRoutes(e)

	s.tasks.RegisterRoutes(e.Group("/v1/tasks"))
	s.audit.RegisterRoutes(e.Group("/v1/audit-logs"))

	// Swagger documentation route
	e.GET("/swagger/*", echoSwagger.WrapHandler)
}

// cors returns the CORS middleware; disabled when origins are empty.
func (s *Server) cors() echo.MiddlewareFunc {
	if s.origins == "" {
		return func(next echo.HandlerFunc) echo.HandlerFunc { return next }
	}
	origins := strings.Split(s.origins, ",")
	for i, o := range origins {
		origins[i] = strings.TrimSpace(o)
	}
	return middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: origins,
		AllowMethods: []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{echo.HeaderContentType, echo.HeaderXRequestID},
	})
}
