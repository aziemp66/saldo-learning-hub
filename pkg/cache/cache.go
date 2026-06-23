// Package cache holds a minimal cache abstraction. Phase 0 / the Initializer does
// not use a cache; the interface exists so later phases (Redis balance cache,
// CQRS read models) can slot in without touching call sites.
package cache

import (
	"context"
	"errors"
	"time"
)

// ErrMiss is returned by Get when no value is stored for the key.
var ErrMiss = errors.New("cache miss")

// Cache is a tiny key/value contract with TTL.
type Cache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}
