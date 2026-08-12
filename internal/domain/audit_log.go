// Package domain contains the business entities of the service.
package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrAuditEntityEmpty = errors.New("audit log entity name must not be empty")
	ErrAuditActionEmpty = errors.New("audit log action must not be empty")
)

// AuditLog is an immutable domain entity representing a recorded action or event.
type AuditLog struct {
	ID         ID
	EntityName string
	EntityID   ID
	Action     string
	Payload    string
	CreatedAt  time.Time
}

// NewAuditLog creates a validated AuditLog entity.
func NewAuditLog(id ID, entityName string, entityID ID, action, payload string, now time.Time) (AuditLog, error) {
	if err := validateID(id); err != nil {
		return AuditLog{}, err
	}
	entityName = strings.TrimSpace(entityName)
	if entityName == "" {
		return AuditLog{}, ErrAuditEntityEmpty
	}
	action = strings.TrimSpace(action)
	if action == "" {
		return AuditLog{}, ErrAuditActionEmpty
	}
	return AuditLog{
		ID:         id,
		EntityName: entityName,
		EntityID:   entityID,
		Action:     action,
		Payload:    strings.TrimSpace(payload),
		CreatedAt:  now.UTC(),
	}, nil
}
