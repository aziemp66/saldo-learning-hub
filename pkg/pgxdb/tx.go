// Package pgxdb: transaction manager (Unit-of-Work).
package pgxdb

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TxManager runs a callback inside a single transaction, committing on success
// and rolling back on any error or panic. Repositories built from the supplied
// pgx.Tx all enlist in the SAME unit of work -- the idiomatic way to make a
// cross-aggregate operation atomic without each repo opening its own tx.
//
// Phase 0's ledger repo manages its own single-aggregate tx directly; this
// manager is the reusable building block cross-context operations (later phases)
// consume so several repositories can share one transaction.
type TxManager struct{ pool *pgxpool.Pool }

// NewTxManager builds a TxManager over a pool.
func NewTxManager(pool *pgxpool.Pool) *TxManager { return &TxManager{pool: pool} }

// WithinTx runs fn inside a ReadCommitted transaction. It commits when fn
// returns nil, rolls back on a returned error, and rolls back then re-panics on
// a panic so a held lock is never leaked.
func (m *TxManager) WithinTx(ctx context.Context, fn func(tx pgx.Tx) error) (err error) {
	tx, err := m.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx) // ensure we never leak a held lock on panic
			panic(p)
		}
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
