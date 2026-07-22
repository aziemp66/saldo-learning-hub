// Package postgres is the only layer that touches the DB. It wraps the sqlc
// Querier and maps generated rows to domain entities, normalizing errors.
package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
	"github.com/aziemp66/saldo-learning-hub/services/identity/internal/domain"
	"github.com/aziemp66/saldo-learning-hub/services/identity/internal/platform/db/sqlcgen"
)

type userRepo struct{ q sqlcgen.Querier }

// NewUserRepository builds a repository over a pgx pool.
func NewUserRepository(db *pgxpool.Pool) domain.UserRepository {
	return &userRepo{q: sqlcgen.New(db)}
}

// NewUserRepositoryWithQuerier injects a Querier directly (used by unit tests
// with a gomock-generated mock -- no real database required).
func NewUserRepositoryWithQuerier(q sqlcgen.Querier) domain.UserRepository {
	return &userRepo{q: q}
}

// isUniqueViolation reports the Postgres unique_violation SQLSTATE (23505), used
// to surface a duplicate email as domainerr.ErrConflict (409) instead of a 500.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (r *userRepo) Create(ctx context.Context, id, publicID uuid.UUID, email, fullName string) (domain.User, error) {
	row, err := r.q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: id, PublicID: publicID, Email: email, FullName: fullName})
	if isUniqueViolation(err) {
		return domain.User{}, domainerr.ErrConflict // duplicate email
	}
	if err != nil {
		return domain.User{}, err
	}
	return toDomainUser(row), nil
}

func (r *userRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	row, err := r.q.GetUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domainerr.ErrNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return toDomainUser(row), nil
}

func (r *userRepo) GetByPublicID(ctx context.Context, publicID uuid.UUID) (domain.User, error) {
	row, err := r.q.GetUserByPublicID(ctx, publicID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domainerr.ErrNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return toDomainUser(row), nil
}

func (r *userRepo) List(ctx context.Context, limit, offset int32) ([]domain.User, error) {
	rows, err := r.q.ListUsers(ctx, sqlcgen.ListUsersParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, err
	}
	out := make([]domain.User, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainUser(row))
	}
	return out, nil
}

func (r *userRepo) UpdateName(ctx context.Context, id uuid.UUID, fullName string) (domain.User, error) {
	row, err := r.q.UpdateUser(ctx, sqlcgen.UpdateUserParams{ID: id, FullName: fullName})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domainerr.ErrNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return toDomainUser(row), nil
}

func (r *userRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q.DeleteUser(ctx, id)
}
