package postgres_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
	"github.com/aziemp66/saldo-learning-hub/services/identity/internal/platform/db/sqlcgen"
	sqlcmocks "github.com/aziemp66/saldo-learning-hub/services/identity/internal/platform/db/sqlcgen/mocks"
	"github.com/aziemp66/saldo-learning-hub/services/identity/internal/repository/postgres"
)

func TestUserRepo(t *testing.T) {
	id := uuid.New()

	t.Run("maps row to domain user", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		q := sqlcmocks.NewMockQuerier(ctrl)
		q.EXPECT().GetUser(gomock.Any(), id).Return(sqlcgen.User{ID: id, Email: "a@x.com", FullName: "Azie"}, nil)

		repo := postgres.NewUserRepositoryWithQuerier(q)
		u, err := repo.GetByID(context.Background(), id)
		require.NoError(t, err)
		assert.Equal(t, "a@x.com", u.Email)
	})

	t.Run("translates pgx.ErrNoRows to domain.ErrNotFound", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		q := sqlcmocks.NewMockQuerier(ctrl)
		q.EXPECT().GetUserByPublicID(gomock.Any(), id).Return(sqlcgen.User{}, pgx.ErrNoRows)

		repo := postgres.NewUserRepositoryWithQuerier(q)
		_, err := repo.GetByPublicID(context.Background(), id)
		assert.ErrorIs(t, err, domainerr.ErrNotFound)
	})

	t.Run("forwards explicit-field args to the querier", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		q := sqlcmocks.NewMockQuerier(ctrl)
		pid := uuid.New()
		q.EXPECT().
			CreateUser(gomock.Any(), sqlcgen.CreateUserParams{ID: id, PublicID: pid, Email: "a@x.com", FullName: "Azie"}).
			Return(sqlcgen.User{ID: id, PublicID: pid, Email: "a@x.com", FullName: "Azie"}, nil)

		repo := postgres.NewUserRepositoryWithQuerier(q)
		_, err := repo.Create(context.Background(), id, pid, "a@x.com", "Azie")
		require.NoError(t, err)
	})

	t.Run("maps duplicate email (23505) to domain.ErrConflict", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		q := sqlcmocks.NewMockQuerier(ctrl)
		pid := uuid.New()
		q.EXPECT().
			CreateUser(gomock.Any(), sqlcgen.CreateUserParams{ID: id, PublicID: pid, Email: "dup@x.com", FullName: "Azie"}).
			Return(sqlcgen.User{}, &pgconn.PgError{Code: "23505"})

		repo := postgres.NewUserRepositoryWithQuerier(q)
		_, err := repo.Create(context.Background(), id, pid, "dup@x.com", "Azie")
		assert.ErrorIs(t, err, domainerr.ErrConflict)
	})

	t.Run("List maps rows", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		q := sqlcmocks.NewMockQuerier(ctrl)
		q.EXPECT().ListUsers(gomock.Any(), sqlcgen.ListUsersParams{Limit: 10, Offset: 0}).
			Return([]sqlcgen.User{{ID: uuid.New(), Email: "a@x.com"}, {ID: uuid.New(), Email: "b@x.com"}}, nil)

		repo := postgres.NewUserRepositoryWithQuerier(q)
		users, err := repo.List(context.Background(), 10, 0)
		require.NoError(t, err)
		assert.Len(t, users, 2)
	})

	t.Run("UpdateName maps row", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		q := sqlcmocks.NewMockQuerier(ctrl)
		q.EXPECT().UpdateUser(gomock.Any(), sqlcgen.UpdateUserParams{ID: id, FullName: "New"}).
			Return(sqlcgen.User{ID: id, FullName: "New"}, nil)

		repo := postgres.NewUserRepositoryWithQuerier(q)
		u, err := repo.UpdateName(context.Background(), id, "New")
		require.NoError(t, err)
		assert.Equal(t, "New", u.FullName)
	})

	t.Run("UpdateName no rows → ErrNotFound", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		q := sqlcmocks.NewMockQuerier(ctrl)
		q.EXPECT().UpdateUser(gomock.Any(), gomock.Any()).Return(sqlcgen.User{}, pgx.ErrNoRows)

		repo := postgres.NewUserRepositoryWithQuerier(q)
		_, err := repo.UpdateName(context.Background(), id, "New")
		assert.ErrorIs(t, err, domainerr.ErrNotFound)
	})

	t.Run("GetByID maps row", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		q := sqlcmocks.NewMockQuerier(ctrl)
		q.EXPECT().GetUser(gomock.Any(), id).Return(sqlcgen.User{ID: id, Email: "a@x.com"}, nil)

		repo := postgres.NewUserRepositoryWithQuerier(q)
		u, err := repo.GetByID(context.Background(), id)
		require.NoError(t, err)
		assert.Equal(t, "a@x.com", u.Email)
	})

	t.Run("GetByPublicID maps row", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		q := sqlcmocks.NewMockQuerier(ctrl)
		pid := uuid.New()
		q.EXPECT().GetUserByPublicID(gomock.Any(), pid).Return(sqlcgen.User{PublicID: pid, Email: "a@x.com"}, nil)

		repo := postgres.NewUserRepositoryWithQuerier(q)
		u, err := repo.GetByPublicID(context.Background(), pid)
		require.NoError(t, err)
		assert.Equal(t, "a@x.com", u.Email)
	})

	t.Run("Delete forwards to querier", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		q := sqlcmocks.NewMockQuerier(ctrl)
		q.EXPECT().DeleteUser(gomock.Any(), id).Return(nil)

		repo := postgres.NewUserRepositoryWithQuerier(q)
		require.NoError(t, repo.Delete(context.Background(), id))
	})
}
