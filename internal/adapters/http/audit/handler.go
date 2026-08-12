// Package audit implements the HTTP handlers for querying audit logs.
package audit

import (
	"net/http"

	"github.com/labstack/echo/v4"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/audit"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// Handler owns the audit logs HTTP handlers.
type Handler struct {
	lister driver.AuditLogLister
}

// NewHandler creates a new audit log HTTP handler.
func NewHandler(lister driver.AuditLogLister) *Handler {
	return &Handler{lister: lister}
}

// RegisterRoutes wires the audit log routes onto an echo group.
func (h *Handler) RegisterRoutes(g *echo.Group) {
	g.GET("", h.list)
}

// list handles GET /v1/audit-logs?entity_name=...&entity_id=...
//
//	@Summary		List audit logs
//	@Description	List audit logs, optionally filtered by entity_name and entity_id
//	@Tags			audit-logs
//	@Accept			json
//	@Produce		json
//	@Param			entity_name	query	string	false	"Filter by entity name"
//	@Param			entity_id		query	string	false	"Filter by entity ID"
//	@Success		200			{object}	listAuditLogsResponse
//	@Failure		400			{object}	http.ErrorBody
//	@Router			/v1/audit-logs [get]
func (h *Handler) list(c echo.Context) error {
	entityName := c.QueryParam("entity_name")
	entityID := domain.ID(c.QueryParam("entity_id"))

	logs, err := h.lister.ListAuditLogs(c.Request().Context(), entityName, entityID)
	if err != nil {
		return err
	}

	resp := listAuditLogsResponse{AuditLogs: make([]auditLogResponse, 0, len(logs))}
	for _, l := range logs {
		resp.AuditLogs = append(resp.AuditLogs, newAuditLogResponse(l))
	}
	return c.JSON(http.StatusOK, resp)
}
