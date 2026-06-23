package postgres_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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
}
