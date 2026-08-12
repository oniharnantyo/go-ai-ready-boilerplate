// Package postgres implements repository driven ports with pgx and go-sqlbuilder.
package postgres

import (
	"context"
	"fmt"

	"github.com/huandu/go-sqlbuilder"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

const tableAuditLogs = "audit_logs"

var colsAuditLogs = []string{"id", "entity_name", "entity_id", "action", "payload", "created_at"}

// AuditLogRepository is a pgx-backed repository for the audit_logs table.
type AuditLogRepository struct {
	pool *pgxpool.Pool
}

// NewAuditLogRepository creates a new AuditLogRepository satisfying repositories.AuditLogRepository.
func NewAuditLogRepository(pool *pgxpool.Pool) repositories.AuditLogRepository {
	return &AuditLogRepository{pool: pool}
}

func (r *AuditLogRepository) db(ctx context.Context) DBTX {
	return dbFromContext(ctx, r.pool)
}

func (r *AuditLogRepository) Record(ctx context.Context, log domain.AuditLog) error {
	ib := sqlbuilder.PostgreSQL.NewInsertBuilder()
	ib.InsertInto(tableAuditLogs)
	ib.Cols(colsAuditLogs...)
	ib.Values(log.ID, log.EntityName, log.EntityID, log.Action, log.Payload, log.CreatedAt)
	query, args := ib.Build()

	if _, err := r.db(ctx).Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("record audit log %s: %w", log.ID, err)
	}
	return nil
}

func (r *AuditLogRepository) ListByEntity(ctx context.Context, entityName string, entityID domain.ID) ([]domain.AuditLog, error) {
	sb := sqlbuilder.PostgreSQL.NewSelectBuilder()
	sb.Select(colsAuditLogs...).From(tableAuditLogs)
	sb.Where(
		sb.Equal("entity_name", entityName),
		sb.Equal("entity_id", string(entityID)),
	)
	sb.OrderByAsc("created_at")
	query, args := sb.Build()

	rows, err := r.db(ctx).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list audit logs by entity: %w", err)
	}
	defer rows.Close()

	var out []domain.AuditLog
	for rows.Next() {
		var l domain.AuditLog
		if err := rows.Scan(&l.ID, &l.EntityName, &l.EntityID, &l.Action, &l.Payload, &l.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan audit log: %w", err)
		}
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate audit logs: %w", err)
	}
	return out, nil
}

func (r *AuditLogRepository) List(ctx context.Context, limit int) ([]domain.AuditLog, error) {
	if limit <= 0 {
		limit = 100
	}
	sb := sqlbuilder.PostgreSQL.NewSelectBuilder()
	sb.Select(colsAuditLogs...).From(tableAuditLogs)
	sb.OrderByDesc("created_at")
	sb.Limit(limit)
	query, args := sb.Build()

	rows, err := r.db(ctx).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list audit logs: %w", err)
	}
	defer rows.Close()

	var out []domain.AuditLog
	for rows.Next() {
		var l domain.AuditLog
		if err := rows.Scan(&l.ID, &l.EntityName, &l.EntityID, &l.Action, &l.Payload, &l.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan audit log: %w", err)
		}
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate audit logs: %w", err)
	}
	return out, nil
}
