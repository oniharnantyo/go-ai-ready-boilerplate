// Package health owns the liveness/readiness endpoints of the HTTP
// driver adapter.
package health

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
)

// Pinger reports the readiness of the backing stores for GET /readyz.
// The composition root passes the driven adapter (which implements it).
type Pinger interface {
	Ping(ctx context.Context) error
}

// Handler owns the health endpoints; pingers report store readiness.
type Handler struct {
	pingers map[string]Pinger
}

// NewHandler assembles the health endpoints around named pingers.
func NewHandler(pingers map[string]Pinger) *Handler {
	return &Handler{pingers: pingers}
}

// RegisterRoutes wires /healthz and /readyz onto the echo instance.
func (h *Handler) RegisterRoutes(e *echo.Echo) {
	e.GET("/healthz", h.healthz)
	e.GET("/readyz", h.readyz)
}

type response struct {
	Status string `json:"status"`
	Time   string `json:"time"`
}

// healthz reports liveness (always 200 when the process is up).
//
//	@Summary		Liveness probe
//	@Description	Check if the process is alive
//	@Tags			health
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	response
//	@Router			/healthz [get]
func (h *Handler) healthz(c echo.Context) error {
	return c.JSON(http.StatusOK, response{
		Status: "ok",
		Time:   time.Now().UTC().Format(time.RFC3339),
	})
}

// readyz verifies the backing stores are reachable. On failure it
// returns a 503 that the adapter-wide error handler maps onto the
// envelope with code "not_ready".
//
//	@Summary		Readiness probe
//	@Description	Check if dependencies are reachable
//	@Tags			health
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	response
//	@Failure		503	{object}	http.ErrorBody
//	@Router			/readyz [get]
func (h *Handler) readyz(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 2*time.Second)
	defer cancel()

	type pingResult struct {
		name string
		err  error
	}

	var wg sync.WaitGroup
	resultCh := make(chan pingResult, len(h.pingers))

	for name, pinger := range h.pingers {
		wg.Add(1)
		go func(n string, p Pinger) {
			defer wg.Done()
			if err := p.Ping(ctx); err != nil {
				resultCh <- pingResult{n, err}
			}
		}(name, pinger)
	}

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	var failures []string
	for result := range resultCh {
		failures = append(failures, fmt.Sprintf("%s: %v", result.name, result.err))
	}

	if len(failures) > 0 {
		return echo.NewHTTPError(http.StatusServiceUnavailable,
			fmt.Sprintf("health check failed: %s", strings.Join(failures, ", ")))
	}

	return c.JSON(http.StatusOK, response{
		Status: "ready",
		Time:   time.Now().UTC().Format(time.RFC3339),
	})
}
