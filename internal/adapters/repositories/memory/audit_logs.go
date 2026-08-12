// Package memory provides in-memory repository implementations for testing and development.
package memory

import (
	"context"
	"sort"
	"sync"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// AuditLogStore is a thread-safe in-memory AuditLogRepository.
type AuditLogStore struct {
	mu   sync.RWMutex
	logs []domain.AuditLog
}

// NewAuditLogStore creates a new in-memory AuditLogStore satisfying repositories.AuditLogRepository.
func NewAuditLogStore() repositories.AuditLogRepository {
	return &AuditLogStore{logs: make([]domain.AuditLog, 0)}
}

func (s *AuditLogStore) Record(_ context.Context, log domain.AuditLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.logs = append(s.logs, log)
	return nil
}

func (s *AuditLogStore) ListByEntity(_ context.Context, entityName string, entityID domain.ID) ([]domain.AuditLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.AuditLog, 0)
	for _, l := range s.logs {
		if l.EntityName == entityName && l.EntityID == entityID {
			out = append(out, l)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (s *AuditLogStore) List(_ context.Context, limit int) ([]domain.AuditLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > len(s.logs) {
		limit = len(s.logs)
	}
	out := make([]domain.AuditLog, limit)
	copy(out, s.logs[:limit])
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}
