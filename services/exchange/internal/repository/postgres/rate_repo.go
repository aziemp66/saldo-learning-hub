// Package postgres is the only Exchange layer that touches the DB. It wraps the
// sqlc-generated Querier over the fx_rates store.
package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
	"github.com/aziemp66/saldo-learning-hub/services/exchange/internal/domain"
	"github.com/aziemp66/saldo-learning-hub/services/exchange/internal/platform/db/sqlcgen"
)

type rateRepo struct{ q sqlcgen.Querier }

// NewRateRepository builds the FX rate repository over a pgx pool.
func NewRateRepository(db *pgxpool.Pool) domain.RateRepository {
	return &rateRepo{q: sqlcgen.New(db)}
}

// NewRateRepositoryWithQuerier injects a Querier directly (unit tests).
func NewRateRepositoryWithQuerier(q sqlcgen.Querier) domain.RateRepository {
	return &rateRepo{q: q}
}

func (r *rateRepo) GetLatest(ctx context.Context, base, quote string) (domain.Rate, error) {
	row, err := r.q.GetLatestRate(ctx, sqlcgen.GetLatestRateParams{Base: base, Quote: quote})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Rate{}, domainerr.ErrNotFound
	}
	if err != nil {
		return domain.Rate{}, err
	}
	return domain.Rate{Base: row.Base, Quote: row.Quote, Rate: row.Rate}, nil
}

func (r *rateRepo) Insert(ctx context.Context, id uuid.UUID, base, quote string, rate float64) (domain.Rate, error) {
	row, err := r.q.InsertRate(ctx, sqlcgen.InsertRateParams{ID: id, Base: base, Quote: quote, Rate: rate})
	if err != nil {
		return domain.Rate{}, err
	}
	return domain.Rate{Base: row.Base, Quote: row.Quote, Rate: row.Rate}, nil
}
