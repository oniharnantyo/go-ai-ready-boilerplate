// Package postgres implements the TaskRepository driven port with pgx and go-sqlbuilder.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/huandu/go-sqlbuilder"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// TaskRepository is a pgx-backed repository for the tasks table.
type TaskRepository struct {
	pool *pgxpool.Pool
}

// NewTaskRepository creates a new TaskRepository satisfying repositories.TaskRepository.
func NewTaskRepository(pool *pgxpool.Pool) repositories.TaskRepository {
	return &TaskRepository{pool: pool}
}

const tableTasks = "tasks"

var colsTasks = []string{"id", "title", "description", "status", "due_at", "created_at", "updated_at"}

func (r *TaskRepository) db(ctx context.Context) DBTX {
	return dbFromContext(ctx, r.pool)
}

func (r *TaskRepository) Create(ctx context.Context, t domain.Task) error {
	ib := sqlbuilder.PostgreSQL.NewInsertBuilder()
	ib.InsertInto(tableTasks)
	ib.Cols(colsTasks...)
	ib.Values(t.ID, t.Title, t.Description, t.Status, t.DueAt, t.CreatedAt, t.UpdatedAt)
	query, args := ib.Build()

	if _, err := r.db(ctx).Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("create task %s: %w", t.ID, err)
	}
	return nil
}

func (r *TaskRepository) GetByID(ctx context.Context, id domain.ID) (domain.Task, error) {
	sb := sqlbuilder.PostgreSQL.NewSelectBuilder()
	sb.Select(colsTasks...).From(tableTasks)
	sb.Where(sb.Equal("id", string(id)))
	query, args := sb.Build()

	var t domain.Task
	err := r.db(ctx).QueryRow(ctx, query, args...).Scan(
		&t.ID, &t.Title, &t.Description, &t.Status, &t.DueAt, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Task{}, domain.ErrNotFound
		}
		return domain.Task{}, fmt.Errorf("get task %s: %w", id, err)
	}
	return t, nil
}

func (r *TaskRepository) List(ctx context.Context, status domain.Status) ([]domain.Task, error) {
	sb := sqlbuilder.PostgreSQL.NewSelectBuilder()
	sb.Select(colsTasks...).From(tableTasks)
	if status != "" {
		sb.Where(sb.Equal("status", string(status)))
	}
	sb.OrderByAsc("created_at")
	query, args := sb.Build()

	rows, err := r.db(ctx).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()

	var out []domain.Task
	for rows.Next() {
		var t domain.Task
		if err := rows.Scan(
			&t.ID, &t.Title, &t.Description, &t.Status, &t.DueAt, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tasks: %w", err)
	}
	return out, nil
}

func (r *TaskRepository) Update(ctx context.Context, t domain.Task) error {
	ub := sqlbuilder.PostgreSQL.NewUpdateBuilder()
	ub.Update(tableTasks)
	ub.Set(
		ub.Assign("title", t.Title),
		ub.Assign("description", t.Description),
		ub.Assign("status", string(t.Status)),
		ub.Assign("due_at", t.DueAt),
		ub.Assign("updated_at", t.UpdatedAt),
	)
	ub.Where(ub.Equal("id", string(t.ID)))
	query, args := ub.Build()

	tag, err := r.db(ctx).Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update task %s: %w", t.ID, err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *TaskRepository) Delete(ctx context.Context, id domain.ID) error {
	db := sqlbuilder.PostgreSQL.NewDeleteBuilder()
	db.DeleteFrom(tableTasks)
	db.Where(db.Equal("id", string(id)))
	query, args := db.Build()

	if _, err := r.db(ctx).Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("delete task %s: %w", id, err)
	}
	return nil
}
