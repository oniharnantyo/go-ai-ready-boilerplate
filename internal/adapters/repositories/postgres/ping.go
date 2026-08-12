// Package postgres provides stack-level health checking for PostgreSQL.
package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Ping implements readiness checking for postgres connectivity.
type Ping struct {
	pool *pgxpool.Pool
}

// NewPing creates a postgres ping implementation.
func NewPing(pool *pgxpool.Pool) *Ping {
	return &Ping{pool: pool}
}

// Ping checks postgres connectivity.
func (p *Ping) Ping(ctx context.Context) error {
	return p.pool.Ping(ctx)
}
