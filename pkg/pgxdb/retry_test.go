package pgxdb_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aziemp66/saldo-learning-hub/pkg/pgxdb"
)

func TestIsSerializationFailure(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"serialization_failure 40001", &pgconn.PgError{Code: "40001"}, true},
		{"deadlock_detected 40P01", &pgconn.PgError{Code: "40P01"}, true},
		{"wrapped 40001", errors.Join(errors.New("ctx"), &pgconn.PgError{Code: "40001"}), true},
		{"unique_violation 23505", &pgconn.PgError{Code: "23505"}, false},
		{"plain error", errors.New("boom"), false},
		{"nil", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, pgxdb.IsSerializationFailure(tt.err))
		})
	}
}

func TestWithRetry(t *testing.T) {
	t.Run("returns immediately on success", func(t *testing.T) {
		calls := 0
		err := pgxdb.WithRetry(context.Background(), 3, func() error {
			calls++
			return nil
		})
		require.NoError(t, err)
		assert.Equal(t, 1, calls)
	})

	t.Run("does not retry a non-serialization error", func(t *testing.T) {
		calls := 0
		sentinel := errors.New("bad request")
		err := pgxdb.WithRetry(context.Background(), 3, func() error {
			calls++
			return sentinel
		})
		assert.ErrorIs(t, err, sentinel)
		assert.Equal(t, 1, calls)
	})

	t.Run("retries serialization failures up to maxAttempts", func(t *testing.T) {
		calls := 0
		err := pgxdb.WithRetry(context.Background(), 3, func() error {
			calls++
			return &pgconn.PgError{Code: "40001"}
		})
		assert.True(t, pgxdb.IsSerializationFailure(err))
		assert.Equal(t, 3, calls) // exhausted all attempts
	})

	t.Run("succeeds on a later attempt", func(t *testing.T) {
		calls := 0
		err := pgxdb.WithRetry(context.Background(), 5, func() error {
			calls++
			if calls < 3 {
				return &pgconn.PgError{Code: "40001"}
			}
			return nil
		})
		require.NoError(t, err)
		assert.Equal(t, 3, calls)
	})

	t.Run("stops when the context is cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		calls := 0
		err := pgxdb.WithRetry(ctx, 5, func() error {
			calls++
			return &pgconn.PgError{Code: "40001"}
		})
		assert.ErrorIs(t, err, context.Canceled)
		assert.Equal(t, 1, calls) // aborted after the first conflict
	})
}
