// Package memory provides stack-level health checking for in-memory store.
package memory

import (
	"context"
)

// Ping implements readiness checking for in-memory store (always ready).
type Ping struct{}

// NewPing creates a memory ping implementation.
func NewPing() *Ping {
	return &Ping{}
}

// Ping reports readiness; always healthy for in-memory store.
func (p *Ping) Ping(context.Context) error {
	return nil
}
