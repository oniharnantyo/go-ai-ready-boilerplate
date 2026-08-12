package audit

import (
	"context"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/audit"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// ListAuditLogsUsecase is the standalone implementation of the
// driver.AuditLogLister port.
type ListAuditLogsUsecase struct {
	repo repositories.AuditLogRepository
}

// NewListAuditLogsUsecase creates a new ListAuditLogsUsecase.
func NewListAuditLogsUsecase(repo repositories.AuditLogRepository) driver.AuditLogLister {
	return &ListAuditLogsUsecase{repo: repo}
}

// ListAuditLogs retrieves audit logs filtered by entity or recent entries.
func (u *ListAuditLogsUsecase) ListAuditLogs(ctx context.Context, entityName string, entityID domain.ID) ([]domain.AuditLog, error) {
	if entityName != "" && entityID != "" {
		return u.repo.ListByEntity(ctx, entityName, entityID)
	}
	return u.repo.List(ctx, 100)
}
