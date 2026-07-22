// Package pgxdb is the shared database kernel: a tuned pgx connection pool plus
// the transaction-manager (Unit-of-Work) and serialization-retry helpers every
// DB-backed service reuses. It lives in pkg/ because all three DB services
// (identity, accounting, exchange) need the same connection tuning and tx
// semantics -- the split-monorepo home for what a single-module layout would
// place under internal/platform/db.
package pgxdb

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Pool tuning defaults. These are a sane starting point for one service; size
// MaxConns against Postgres' max_connections divided by the replica count and
// leave headroom for migrations and psql. See the pool-sizing formula:
//
//	MaxConns per replica x replica count + admin overhead <= max_connections
const (
	defaultMaxConns          = 20               // hard ceiling; tune to load-test results
	defaultMinConns          = 2                // keep warm conns to avoid cold-start latency
	defaultMaxConnLifetime   = 30 * time.Minute // recycle to dodge server-side memory growth
	defaultMaxConnIdleTime   = 5 * time.Minute  // release idle conns back to Postgres
	defaultHealthCheckPeriod = 1 * time.Minute  // prune dead conns proactively
	// statementTimeout is a server-side backstop (ms) so a runaway query can
	// never pin a connection forever, independent of any ctx deadline.
	statementTimeoutMillis = "3000"
)

// NewPool builds a tuned pgx pool from a DSN and verifies it with a Ping. Unlike
// a bare pgxpool.New it caps connections, recycles them, and sets a server-side
// statement_timeout so a slow query cannot exhaust the pool and starve healthy
// requests (the classic connection-pool-exhaustion outage).
func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = defaultMaxConns
	cfg.MinConns = defaultMinConns
	cfg.MaxConnLifetime = defaultMaxConnLifetime
	cfg.MaxConnIdleTime = defaultMaxConnIdleTime
	cfg.HealthCheckPeriod = defaultHealthCheckPeriod
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = statementTimeoutMillis

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}
