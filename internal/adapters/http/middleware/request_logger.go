// Package middleware holds reusable echo middleware owned by the HTTP
// driver adapter.
package middleware

import (
	"time"

	"github.com/labstack/echo/v4"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/pkg/logger"
)

// RequestLogger logs one line per request with status, duration and
// request id (set by echo's RequestID middleware). Handlers return
// errors to echo's router, which writes the response AFTER the
// middleware chain unwinds; the error handler is therefore invoked
// here so the recorded status reflects the final response.
func RequestLogger(log logger.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c)
			if err != nil {
				c.Error(err)
			}
			log.Info("http request",
				"method", c.Request().Method,
				"path", c.Request().URL.Path,
				"status", c.Response().Status,
				"duration_ms", time.Since(start).Milliseconds(),
				"request_id", c.Response().Header().Get(echo.HeaderXRequestID),
			)
			return err
		}
	}
}
