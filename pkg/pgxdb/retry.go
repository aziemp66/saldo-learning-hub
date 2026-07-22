// Package pgxdb: serialization-failure retry helper.
package pgxdb

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// IsSerializationFailure reports the retryable serialization_failure (40001) and
// deadlock_detected (40P01) SQLSTATEs. Under SERIALIZABLE isolation Postgres
// aborts one conflicting transaction with these codes instead of blocking.
func IsSerializationFailure(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "40001" || pgErr.Code == "40P01"
	}
	return false
}

// WithRetry retries fn while Postgres reports a serialization conflict, up to
// maxAttempts. Each retried operation MUST be idempotent (or deduped by an
// idempotency key) for this to be safe. It stops early if ctx is cancelled and
// returns the last error otherwise.
func WithRetry(ctx context.Context, maxAttempts int, fn func() error) error {
	var err error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err = fn(); !IsSerializationFailure(err) {
			return err // success or a non-retryable error
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
	}
	return err
}
