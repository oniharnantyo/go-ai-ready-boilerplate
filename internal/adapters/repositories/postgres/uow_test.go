package postgres

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDBFromContext_NoTx_ReturnsPool(t *testing.T) {
	// Without a tx in the context the function must return the pool itself.
	pool := &pgxpool.Pool{} // zero-value Pool; enough to verify identity
	ctx := context.Background()
	got := dbFromContext(ctx, pool)
	if got != pool {
		t.Errorf("expected pool to be returned, got %v", got)
	}
}

func TestDBFromContext_WithTxKey_ReturnsPool(t *testing.T) {
	// A value stored under the key but with the wrong type (e.g. a string)
	// must not match the pgx.Tx assertion, so the pool is returned instead.
	pool := &pgxpool.Pool{}
	ctx := context.WithValue(context.Background(), txContextKey{}, "not-a-tx")
	got := dbFromContext(ctx, pool)
	if got != pool {
		t.Errorf("expected pool fallback on type mismatch, got %v", got)
	}
}

func TestNewUnitOfWork_ReturnsNonNil(t *testing.T) {
	// Constructors are always called with a valid pool at the composition root;
	// this test simply verifies the constructor does not panic or return nil.
	pool := &pgxpool.Pool{}
	uow := NewUnitOfWork(pool)
	if uow == nil {
		t.Fatal("expected non-nil UnitOfWork")
	}
}
