package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/platform/db/sqlcgen"
	sqlcmocks "github.com/aziemp66/saldo-learning-hub/services/accounting/internal/platform/db/sqlcgen/mocks"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/repository/postgres"
)

func pgtime(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func TestAccountRepo_Create(t *testing.T) {
	ctx := context.Background()
	id, pid, uid := uuid.New(), uuid.New(), uuid.New()

	ctrl := gomock.NewController(t)
	q := sqlcmocks.NewMockQuerier(ctrl)
	q.EXPECT().CreateAccount(ctx, sqlcgen.CreateAccountParams{
		ID: id, PublicID: pid, UserID: uid, Currency: "USD",
	}).Return(sqlcgen.Account{
		ID: id, PublicID: pid, UserID: uid, Currency: "USD", Status: "active",
		CreatedAt: pgtime(time.Now()),
	}, nil)

	repo := postgres.NewAccountRepositoryWithQuerier(q)
	acc, err := repo.Create(ctx, id, pid, uid, "USD")
	require.NoError(t, err)
	assert.Equal(t, "USD", acc.Currency)
	assert.Equal(t, "active", acc.Status)
}

func TestAccountRepo_GetByID(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()

	t.Run("maps row to domain account", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		q := sqlcmocks.NewMockQuerier(ctrl)
		q.EXPECT().GetAccount(ctx, id).Return(sqlcgen.Account{
			ID: id, Currency: "EUR", Status: "active", CreatedAt: pgtime(time.Now()),
		}, nil)

		repo := postgres.NewAccountRepositoryWithQuerier(q)
		acc, err := repo.GetByID(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, "EUR", acc.Currency)
	})

	t.Run("no rows → ErrNotFound", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		q := sqlcmocks.NewMockQuerier(ctrl)
		q.EXPECT().GetAccount(ctx, id).Return(sqlcgen.Account{}, pgx.ErrNoRows)

		repo := postgres.NewAccountRepositoryWithQuerier(q)
		_, err := repo.GetByID(ctx, id)
		assert.ErrorIs(t, err, domainerr.ErrNotFound)
	})
}

func TestAccountRepo_GetByPublicID(t *testing.T) {
	ctx := context.Background()
	pid := uuid.New()

	t.Run("maps row to domain account", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		q := sqlcmocks.NewMockQuerier(ctrl)
		q.EXPECT().GetAccountByPublicID(ctx, pid).Return(sqlcgen.Account{
			ID: uuid.New(), PublicID: pid, Currency: "IDR", Status: "active", CreatedAt: pgtime(time.Now()),
		}, nil)

		repo := postgres.NewAccountRepositoryWithQuerier(q)
		acc, err := repo.GetByPublicID(ctx, pid)
		require.NoError(t, err)
		assert.Equal(t, "IDR", acc.Currency)
	})

	t.Run("no rows → ErrNotFound", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		q := sqlcmocks.NewMockQuerier(ctrl)
		q.EXPECT().GetAccountByPublicID(ctx, pid).Return(sqlcgen.Account{}, pgx.ErrNoRows)

		repo := postgres.NewAccountRepositoryWithQuerier(q)
		_, err := repo.GetByPublicID(ctx, pid)
		assert.ErrorIs(t, err, domainerr.ErrNotFound)
	})
}

func TestAccountRepo_List(t *testing.T) {
	ctx := context.Background()

	ctrl := gomock.NewController(t)
	q := sqlcmocks.NewMockQuerier(ctrl)
	q.EXPECT().ListAccounts(ctx, sqlcgen.ListAccountsParams{Limit: 10, Offset: 0}).Return([]sqlcgen.Account{
		{ID: uuid.New(), Currency: "USD", Status: "active", CreatedAt: pgtime(time.Now())},
		{ID: uuid.New(), Currency: "EUR", Status: "active", CreatedAt: pgtime(time.Now())},
	}, nil)

	repo := postgres.NewAccountRepositoryWithQuerier(q)
	accs, err := repo.List(ctx, 10, 0)
	require.NoError(t, err)
	assert.Len(t, accs, 2)
}

func TestAccountRepo_Delete(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()

	ctrl := gomock.NewController(t)
	q := sqlcmocks.NewMockQuerier(ctrl)
	q.EXPECT().DeleteAccount(ctx, id).Return(nil)

	repo := postgres.NewAccountRepositoryWithQuerier(q)
	err := repo.Delete(ctx, id)
	require.NoError(t, err)
}

func TestAccountRepo_ListByUser(t *testing.T) {
	ctx := context.Background()
	uid := uuid.New()

	ctrl := gomock.NewController(t)
	q := sqlcmocks.NewMockQuerier(ctrl)
	q.EXPECT().ListAccountsByUser(ctx, sqlcgen.ListAccountsByUserParams{UserID: uid, Limit: 10, Offset: 0}).
		Return([]sqlcgen.Account{{ID: uuid.New(), UserID: uid, Currency: "USD", CreatedAt: pgtime(time.Now())}}, nil)

	repo := postgres.NewAccountRepositoryWithQuerier(q)
	accs, err := repo.ListByUser(ctx, uid, 10, 0)
	require.NoError(t, err)
	assert.Len(t, accs, 1)
}

func TestAccountRepo_CreateError(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	q := sqlcmocks.NewMockQuerier(ctrl)
	q.EXPECT().CreateAccount(ctx, gomock.Any()).Return(sqlcgen.Account{}, errors.New("db error"))

	repo := postgres.NewAccountRepositoryWithQuerier(q)
	_, err := repo.Create(ctx, uuid.New(), uuid.New(), uuid.New(), "USD")
	assert.Error(t, err)
}

func TestAccountRepo_GetByIDOtherError(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	ctrl := gomock.NewController(t)
	q := sqlcmocks.NewMockQuerier(ctrl)
	q.EXPECT().GetAccount(ctx, id).Return(sqlcgen.Account{}, errors.New("db error"))

	repo := postgres.NewAccountRepositoryWithQuerier(q)
	_, err := repo.GetByID(ctx, id)
	assert.Error(t, err)
}

func TestAccountRepo_Balance(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()

	ctrl := gomock.NewController(t)
	q := sqlcmocks.NewMockQuerier(ctrl)
	q.EXPECT().GetAccountBalance(ctx, id).Return(int64(12345), nil)

	repo := postgres.NewAccountRepositoryWithQuerier(q)
	bal, err := repo.Balance(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, int64(12345), bal)
}
