// Package postgres is the only Accounting layer that touches the DB. Simple CRUD
// runs over a pool-backed Querier; the ledger's multi-statement transactions own
// the pool directly.
package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/domain"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/platform/db/sqlcgen"
)

type accountRepo struct{ q sqlcgen.Querier }

// NewAccountRepository builds a repository over a pgx pool.
func NewAccountRepository(db *pgxpool.Pool) domain.AccountRepository {
	return &accountRepo{q: sqlcgen.New(db)}
}

// NewAccountRepositoryWithQuerier injects a Querier directly (unit tests).
func NewAccountRepositoryWithQuerier(q sqlcgen.Querier) domain.AccountRepository {
	return &accountRepo{q: q}
}

func (r *accountRepo) Create(ctx context.Context, id, publicID, userID uuid.UUID, currency string) (domain.Account, error) {
	row, err := r.q.CreateAccount(ctx, sqlcgen.CreateAccountParams{ID: id, PublicID: publicID, UserID: userID, Currency: currency})
	if err != nil {
		return domain.Account{}, err
	}
	return toDomainAccount(row), nil
}

func (r *accountRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.Account, error) {
	row, err := r.q.GetAccount(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Account{}, domainerr.ErrNotFound
	}
	if err != nil {
		return domain.Account{}, err
	}
	return toDomainAccount(row), nil
}

func (r *accountRepo) GetByPublicID(ctx context.Context, publicID uuid.UUID) (domain.Account, error) {
	row, err := r.q.GetAccountByPublicID(ctx, publicID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Account{}, domainerr.ErrNotFound
	}
	if err != nil {
		return domain.Account{}, err
	}
	return toDomainAccount(row), nil
}

func (r *accountRepo) List(ctx context.Context, limit, offset int32) ([]domain.Account, error) {
	rows, err := r.q.ListAccounts(ctx, sqlcgen.ListAccountsParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Account, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainAccount(row))
	}
	return out, nil
}

func (r *accountRepo) ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int32) ([]domain.Account, error) {
	rows, err := r.q.ListAccountsByUser(ctx, sqlcgen.ListAccountsByUserParams{UserID: userID, Limit: limit, Offset: offset})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Account, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainAccount(row))
	}
	return out, nil
}

func (r *accountRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q.DeleteAccount(ctx, id)
}

func (r *accountRepo) Balance(ctx context.Context, id uuid.UUID) (int64, error) {
	return r.q.GetAccountBalance(ctx, id)
}
