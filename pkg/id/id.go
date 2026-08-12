// Package id provides UUID-based identifier generation.
package id

import "github.com/google/uuid"

// New returns a new random UUID (UUIDv4).
func New() string {
	return uuid.New().String()
}
