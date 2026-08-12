package http

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/pkg/logger"
)

// ErrorBody is the uniform error envelope.
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail represents error information.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func newErrorResponse(code, message string) ErrorBody {
	return ErrorBody{Error: ErrorDetail{Code: code, Message: message}}
}

// writeEnvelope responds with the uniform error envelope.
func (s *Server) writeEnvelope(c echo.Context, status int, code, message string) error {
	return c.JSON(status, newErrorResponse(code, message))
}

// errorHandler is the echo HTTP error handler: it maps domain errors
// and transport errors onto the uniform error envelope.
func (s *Server) errorHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}
	switch {
	case errors.Is(err, domain.ErrNotFound):
		_ = s.writeEnvelope(c, http.StatusNotFound, "task_not_found", err.Error())
	case errors.Is(err, domain.ErrTitleEmpty),
		errors.Is(err, domain.ErrTitleTooLong),
		errors.Is(err, domain.ErrInvalidID),
		errors.Is(err, domain.ErrUnknownStatus),
		errors.Is(err, domain.ErrDueDateInPast):
		_ = s.writeEnvelope(c, http.StatusUnprocessableEntity, "task_invalid", err.Error())
	case asStatusTransition(err):
		_ = s.writeEnvelope(c, http.StatusConflict, "invalid_status_transition", err.Error())
	default:
		var he *echo.HTTPError
		if errors.As(err, &he) {
			s.handleHTTPError(c, he)
			return
		}
		logger.Error("unhandled error", "error", err,
			"request_id", c.Response().Header().Get(echo.HeaderXRequestID))
		_ = s.writeEnvelope(c, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}

// handleHTTPError maps echo-level transport errors to the envelope.
func (s *Server) handleHTTPError(c echo.Context, he *echo.HTTPError) {
	msg := fmt.Sprint(he.Message)
	switch he.Code {
	case http.StatusBadRequest:
		// bind/validation failures raised by handlers.
		_ = s.writeEnvelope(c, http.StatusBadRequest, "invalid_request", msg)
	case http.StatusNotFound:
		_ = s.writeEnvelope(c, http.StatusNotFound, "not_found", msg)
	case http.StatusMethodNotAllowed:
		_ = s.writeEnvelope(c, http.StatusMethodNotAllowed, "method_not_allowed", msg)
	case http.StatusServiceUnavailable:
		// readiness failure raised by the health handler.
		_ = s.writeEnvelope(c, http.StatusServiceUnavailable, "not_ready", msg)
	case http.StatusInternalServerError:
		logger.Error("request failed", "error", he,
			"request_id", c.Response().Header().Get(echo.HeaderXRequestID))
		_ = s.writeEnvelope(c, http.StatusInternalServerError, "internal_error", "internal server error")
	default:
		_ = s.writeEnvelope(c, int(he.Code), "http_error", msg)
	}
}

func asStatusTransition(err error) bool {
	var transitionErr *domain.ErrStatusTransition
	return errors.As(err, &transitionErr)
}
