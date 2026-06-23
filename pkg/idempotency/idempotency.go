// Package idempotency provides the idempotency-key contract for money-moving
// requests: persist (key -> result) and replay the stored result on retry, while
// rejecting a reused key whose request body differs.
//
// The durable source of truth in this project is the database (a UNIQUE
// idempotency_key column on journal_entries). This package offers an in-process
// replay/conflict cache that fronts that constraint and is trivially unit
// testable; a Postgres-backed Store implementing the same interface can be added
// without changing callers.
package idempotency

import (
	"context"
	"errors"
	"sync"
	"time"
)

// State is the lifecycle of an idempotency key.
type State string

const (
	StateInProgress State = "in_progress"
	StateCompleted  State = "completed"
	StateFailed     State = "failed"
)

var (
	// ErrConflict means the same key was reused with a different request body.
	ErrConflict = errors.New("idempotency key reused with a different body")
	// ErrInProgress means a request with this key is still being processed.
	ErrInProgress = errors.New("request with this idempotency key is in progress")
)

// Record is the stored outcome for a key.
type Record struct {
	State     State
	BodyHash  string
	Response  []byte
	CreatedAt time.Time
}

// Store persists idempotency records keyed by a client-supplied key.
type Store interface {
	// Begin reserves the key for processing. If the key already exists it returns
	// the stored record and replayed=true; the caller must replay (or reject on a
	// body mismatch / in-progress). On a fresh key it returns replayed=false.
	Begin(ctx context.Context, key, bodyHash string) (rec Record, replayed bool, err error)
	// Complete stores the final response for a previously-begun key.
	Complete(ctx context.Context, key string, response []byte) error
	// Fail marks a previously-begun key as failed so it can be retried.
	Fail(ctx context.Context, key string) error
}

// MemStore is an in-memory Store, safe for concurrent use.
type MemStore struct {
	mu  sync.Mutex
	rec map[string]Record
	now func() time.Time
}

// NewMemStore builds an empty in-memory store.
func NewMemStore() *MemStore {
	return &MemStore{rec: make(map[string]Record), now: time.Now}
}

func (s *MemStore) Begin(_ context.Context, key, bodyHash string) (Record, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r, ok := s.rec[key]; ok {
		if r.BodyHash != bodyHash {
			return r, true, ErrConflict
		}
		if r.State == StateInProgress {
			return r, true, ErrInProgress
		}
		return r, true, nil
	}
	s.rec[key] = Record{State: StateInProgress, BodyHash: bodyHash, CreatedAt: s.now()}
	return s.rec[key], false, nil
}

func (s *MemStore) Complete(_ context.Context, key string, response []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.rec[key]
	if !ok {
		return errors.New("idempotency: complete called for unknown key")
	}
	r.State = StateCompleted
	r.Response = response
	s.rec[key] = r
	return nil
}

func (s *MemStore) Fail(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.rec, key) // drop so a transient failure can be retried cleanly
	return nil
}
