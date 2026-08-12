package audit

import (
	"context"
	"time"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/audit"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// RecordAuditLogUsecase is the standalone implementation of the
// driver.AuditLogRecorder port.
type RecordAuditLogUsecase struct {
	repo repositories.AuditLogRepository
	id   func() domain.ID
	now  func() time.Time
}

// NewRecordAuditLogUsecase creates a new RecordAuditLogUsecase.
func NewRecordAuditLogUsecase(
	repo repositories.AuditLogRepository,
	newID func() domain.ID,
) driver.AuditLogRecorder {
	return &RecordAuditLogUsecase{
		repo: repo,
		id:   newID,
		now:  time.Now,
	}
}

// RecordAuditLog validates and persists an audit log record.
func (u *RecordAuditLogUsecase) RecordAuditLog(ctx context.Context, in driver.RecordAuditLogInput) (domain.AuditLog, error) {
	now := u.now()
	entry, err := domain.NewAuditLog(u.id(), in.EntityName, in.EntityID, in.Action, in.Payload, now)
	if err != nil {
		return domain.AuditLog{}, err
	}
	if err := u.repo.Record(ctx, entry); err != nil {
		return domain.AuditLog{}, err
	}
	return entry, nil
}
