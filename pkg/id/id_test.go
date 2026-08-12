package id_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/pkg/id"
)

func TestNew(t *testing.T) {
	id1 := id.New()
	id2 := id.New()

	// Verify standard UUID format (8-4-4-4-12 with hyphens = 36 chars)
	if len(id1) != 36 {
		t.Fatalf("expected 36 chars (UUID format), got %d (%s)", len(id1), id1)
	}

	// Verify uniqueness
	if id1 == id2 {
		t.Fatalf("expected unique IDs, got duplicate: %s", id1)
	}

	// Verify valid UUID format
	_, err := uuid.Parse(id1)
	if err != nil {
		t.Fatalf("expected valid UUID format: %v", err)
	}
}
