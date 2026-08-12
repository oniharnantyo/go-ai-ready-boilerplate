package postgres

import (
	"testing"
	"time"

	"github.com/huandu/go-sqlbuilder"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

func TestAuditLogRepository_SQLBuilders(t *testing.T) {
	t.Run("Insert SQL Generation", func(t *testing.T) {
		now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		log, err := domain.NewAuditLog("log-1", "task", "task-1", "TASK_CREATED", "payload", now)
		if err != nil {
			t.Fatalf("domain.NewAuditLog failed: %v", err)
		}

		ib := sqlbuilder.PostgreSQL.NewInsertBuilder()
		ib.InsertInto(tableAuditLogs)
		ib.Cols(colsAuditLogs...)
		ib.Values(log.ID, log.EntityName, log.EntityID, log.Action, log.Payload, log.CreatedAt)
		query, args := ib.Build()

		expectedQuery := "INSERT INTO audit_logs (id, entity_name, entity_id, action, payload, created_at) VALUES ($1, $2, $3, $4, $5, $6)"
		if query != expectedQuery {
			t.Errorf("got query %q, want %q", query, expectedQuery)
		}
		if len(args) != 6 {
			t.Errorf("expected 6 arguments, got %d", len(args))
		}
	})

	t.Run("Select By Entity SQL Generation", func(t *testing.T) {
		sb := sqlbuilder.PostgreSQL.NewSelectBuilder()
		sb.Select(colsAuditLogs...).From(tableAuditLogs)
		sb.Where(
			sb.Equal("entity_name", "task"),
			sb.Equal("entity_id", "task-1"),
		)
		sb.OrderByAsc("created_at")
		query, args := sb.Build()

		expectedQuery := "SELECT id, entity_name, entity_id, action, payload, created_at FROM audit_logs WHERE entity_name = $1 AND entity_id = $2 ORDER BY created_at ASC"
		if query != expectedQuery {
			t.Errorf("got query %q, want %q", query, expectedQuery)
		}
		if len(args) != 2 {
			t.Errorf("expected 2 args, got %d", len(args))
		}
	})
}
