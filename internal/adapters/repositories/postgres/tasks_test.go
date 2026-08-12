package postgres

import (
	"strings"
	"testing"
	"time"

	"github.com/huandu/go-sqlbuilder"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

func TestTaskRepository_SQLBuilders(t *testing.T) {
	t.Run("Insert SQL Generation", func(t *testing.T) {
		now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		due := now.Add(24 * time.Hour)
		task, err := domain.New("task-1", "Test Task", "Description", &due, now)
		if err != nil {
			t.Fatalf("domain.New failed: %v", err)
		}

		ib := sqlbuilder.PostgreSQL.NewInsertBuilder()
		ib.InsertInto(tableTasks)
		ib.Cols(colsTasks...)
		ib.Values(task.ID, task.Title, task.Description, task.Status, task.DueAt, task.CreatedAt, task.UpdatedAt)
		query, args := ib.Build()

		expectedQuery := "INSERT INTO tasks (id, title, description, status, due_at, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7)"
		if query != expectedQuery {
			t.Errorf("got query %q, want %q", query, expectedQuery)
		}
		if len(args) != 7 {
			t.Errorf("expected 7 arguments, got %d", len(args))
		}
		if args[0] != domain.ID("task-1") || args[1] != "Test Task" {
			t.Errorf("unexpected args: %v", args)
		}
	})

	t.Run("Select SQL Generation", func(t *testing.T) {
		sb := sqlbuilder.PostgreSQL.NewSelectBuilder()
		sb.Select(colsTasks...).From(tableTasks)
		sb.Where(sb.Equal("id", "task-1"))
		query, args := sb.Build()

		expectedQuery := "SELECT id, title, description, status, due_at, created_at, updated_at FROM tasks WHERE id = $1"
		if query != expectedQuery {
			t.Errorf("got query %q, want %q", query, expectedQuery)
		}
		if len(args) != 1 || args[0] != "task-1" {
			t.Errorf("unexpected args: %v", args)
		}
	})

	t.Run("Update SQL Generation", func(t *testing.T) {
		ub := sqlbuilder.PostgreSQL.NewUpdateBuilder()
		ub.Update(tableTasks)
		ub.Set(
			ub.Assign("title", "Updated Title"),
			ub.Assign("description", "Updated Desc"),
			ub.Assign("status", string(domain.StatusDone)),
			ub.Assign("due_at", nil),
			ub.Assign("updated_at", time.Now()),
		)
		ub.Where(ub.Equal("id", "task-1"))
		query, args := ub.Build()

		if !strings.HasPrefix(query, "UPDATE tasks SET") || !strings.Contains(query, "WHERE id = $") {
			t.Errorf("unexpected update query: %s", query)
		}
		if len(args) != 6 {
			t.Errorf("expected 6 args, got %d", len(args))
		}
	})

	t.Run("Delete SQL Generation", func(t *testing.T) {
		db := sqlbuilder.PostgreSQL.NewDeleteBuilder()
		db.DeleteFrom(tableTasks)
		db.Where(db.Equal("id", "task-1"))
		query, args := db.Build()

		expectedQuery := "DELETE FROM tasks WHERE id = $1"
		if query != expectedQuery {
			t.Errorf("got query %q, want %q", query, expectedQuery)
		}
		if len(args) != 1 || args[0] != "task-1" {
			t.Errorf("unexpected args: %v", args)
		}
	})
}
