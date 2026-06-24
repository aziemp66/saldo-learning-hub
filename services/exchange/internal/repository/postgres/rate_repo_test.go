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
	"github.com/aziemp66/saldo-learning-hub/services/exchange/internal/platform/db/sqlcgen"
	sqlcmocks "github.com/aziemp66/saldo-learning-hub/services/exchange/internal/platform/db/sqlcgen/mocks"
	"github.com/aziemp66/saldo-learning-hub/services/exchange/internal/repository/postgres"
)

func TestRateRepo_GetLatest(t *testing.T) {
	ctx := context.Background()

	t.Run("maps row to domain rate", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		q := sqlcmocks.NewMockQuerier(ctrl)
		q.EXPECT().GetLatestRate(ctx, sqlcgen.GetLatestRateParams{Base: "USD", Quote: "IDR"}).
			Return(sqlcgen.FxRate{ID: uuid.New(), Base: "USD", Quote: "IDR", Rate: 15500}, nil)

		repo := postgres.NewRateRepositoryWithQuerier(q)
		r, err := repo.GetLatest(ctx, "USD", "IDR")
		require.NoError(t, err)
		assert.Equal(t, 15500.0, r.Rate)
	})

	t.Run("no rows → ErrNotFound", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		q := sqlcmocks.NewMockQuerier(ctrl)
		q.EXPECT().GetLatestRate(ctx, sqlcgen.GetLatestRateParams{Base: "USD", Quote: "IDR"}).
			Return(sqlcgen.FxRate{}, pgx.ErrNoRows)

		repo := postgres.NewRateRepositoryWithQuerier(q)
		_, err := repo.GetLatest(ctx, "USD", "IDR")
		assert.ErrorIs(t, err, domainerr.ErrNotFound)
	})
}

func TestRateRepo_Insert(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()

	ctrl := gomock.NewController(t)
	q := sqlcmocks.NewMockQuerier(ctrl)
	q.EXPECT().InsertRate(ctx, sqlcgen.InsertRateParams{ID: id, Base: "USD", Quote: "IDR", Rate: 15500}).
		Return(sqlcgen.FxRate{ID: id, Base: "USD", Quote: "IDR", Rate: 15500}, nil)

	repo := postgres.NewRateRepositoryWithQuerier(q)
	r, err := repo.Insert(ctx, id, "USD", "IDR", 15500)
	require.NoError(t, err)
	assert.Equal(t, "IDR", r.Quote)
}
