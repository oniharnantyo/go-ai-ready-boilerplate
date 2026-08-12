package audit

import (
	"time"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// auditLogResponse is the JSON representation of an audit log entry.
type auditLogResponse struct {
	ID         string    `json:"id"`
	EntityName string    `json:"entity_name"`
	EntityID   string    `json:"entity_id"`
	Action     string    `json:"action"`
	Payload    string    `json:"payload"`
	CreatedAt  time.Time `json:"created_at"`
}

func newAuditLogResponse(l domain.AuditLog) auditLogResponse {
	return auditLogResponse{
		ID:         string(l.ID),
		EntityName: l.EntityName,
		EntityID:   string(l.EntityID),
		Action:     l.Action,
		Payload:    l.Payload,
		CreatedAt:  l.CreatedAt,
	}
}

type listAuditLogsResponse struct {
	AuditLogs []auditLogResponse `json:"audit_logs"`
}
