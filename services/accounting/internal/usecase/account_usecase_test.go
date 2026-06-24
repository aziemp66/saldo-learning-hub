package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/domain"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/mocks"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/usecase"
)

func TestAccountUsecase_Create(t *testing.T) {
	ctx := context.Background()
	userPubID := uuid.New()
	internalUserID := uuid.New()

	t.Run("ok", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockAccountRepository(ctrl)
		verifier := mocks.NewMockUserVerifier(ctrl)

		verifier.EXPECT().ResolveUser(ctx, userPubID).Return(internalUserID, nil)
		repo.EXPECT().Create(ctx, gomock.Any(), gomock.Any(), internalUserID, "USD").Return(domain.Account{
			ID:       uuid.New(),
			PublicID: uuid.New(),
			UserID:   internalUserID,
			Currency: "USD",
			Status:   "active",
		}, nil)

		uc := usecase.NewAccountUsecase(repo, verifier)
		acc, err := uc.Create(ctx, userPubID, "USD")
		require.NoError(t, err)
		assert.Equal(t, "USD", acc.Currency)
	})

	t.Run("invalid currency", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockAccountRepository(ctrl)
		verifier := mocks.NewMockUserVerifier(ctrl)

		uc := usecase.NewAccountUsecase(repo, verifier)
		_, err := uc.Create(ctx, userPubID, "XXX")
		assert.ErrorIs(t, err, domainerr.ErrInvalidCurrency)
	})

	t.Run("user not found propagates", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockAccountRepository(ctrl)
		verifier := mocks.NewMockUserVerifier(ctrl)

		verifier.EXPECT().ResolveUser(ctx, userPubID).Return(uuid.Nil, domainerr.ErrNotFound)

		uc := usecase.NewAccountUsecase(repo, verifier)
		_, err := uc.Create(ctx, userPubID, "USD")
		assert.ErrorIs(t, err, domainerr.ErrNotFound)
	})
}

func TestAccountUsecase_Get(t *testing.T) {
	ctx := context.Background()
	accID := uuid.New()

	t.Run("ok derives balance", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockAccountRepository(ctrl)
		verifier := mocks.NewMockUserVerifier(ctrl)

		repo.EXPECT().GetByID(ctx, accID).Return(domain.Account{ID: accID, Currency: "USD", Status: "active"}, nil)
		repo.EXPECT().Balance(ctx, accID).Return(int64(5000), nil)

		uc := usecase.NewAccountUsecase(repo, verifier)
		acc, err := uc.Get(ctx, accID)
		require.NoError(t, err)
		assert.Equal(t, int64(5000), acc.Balance)
	})

	t.Run("not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockAccountRepository(ctrl)
		verifier := mocks.NewMockUserVerifier(ctrl)

		repo.EXPECT().GetByID(ctx, accID).Return(domain.Account{}, domainerr.ErrNotFound)

		uc := usecase.NewAccountUsecase(repo, verifier)
		_, err := uc.Get(ctx, accID)
		assert.ErrorIs(t, err, domainerr.ErrNotFound)
	})
}

func TestAccountUsecase_ListByUserPublicID(t *testing.T) {
	ctx := context.Background()
	userPubID := uuid.New()
	internalUserID := uuid.New()

	t.Run("ok", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockAccountRepository(ctrl)
		verifier := mocks.NewMockUserVerifier(ctrl)

		verifier.EXPECT().ResolveUser(ctx, userPubID).Return(internalUserID, nil)
		repo.EXPECT().ListByUser(ctx, internalUserID, int32(20), int32(0)).Return([]domain.Account{
			{ID: uuid.New(), UserID: internalUserID, Currency: "USD"},
		}, nil)

		uc := usecase.NewAccountUsecase(repo, verifier)
		accs, err := uc.ListByUserPublicID(ctx, userPubID, 1, 20)
		require.NoError(t, err)
		assert.Len(t, accs, 1)
	})

	t.Run("user not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockAccountRepository(ctrl)
		verifier := mocks.NewMockUserVerifier(ctrl)

		verifier.EXPECT().ResolveUser(ctx, userPubID).Return(uuid.Nil, domainerr.ErrNotFound)

		uc := usecase.NewAccountUsecase(repo, verifier)
		_, err := uc.ListByUserPublicID(ctx, userPubID, 1, 20)
		assert.ErrorIs(t, err, domainerr.ErrNotFound)
	})
}

func TestAccountUsecase_DeleteByPublicID(t *testing.T) {
	ctx := context.Background()
	pubID := uuid.New()
	intID := uuid.New()

	t.Run("ok", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockAccountRepository(ctrl)
		verifier := mocks.NewMockUserVerifier(ctrl)

		repo.EXPECT().GetByPublicID(ctx, pubID).Return(domain.Account{ID: intID, PublicID: pubID}, nil)
		repo.EXPECT().Delete(ctx, intID).Return(nil)

		uc := usecase.NewAccountUsecase(repo, verifier)
		err := uc.DeleteByPublicID(ctx, pubID)
		require.NoError(t, err)
	})

	t.Run("not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockAccountRepository(ctrl)
		verifier := mocks.NewMockUserVerifier(ctrl)

		repo.EXPECT().GetByPublicID(ctx, pubID).Return(domain.Account{}, domainerr.ErrNotFound)

		uc := usecase.NewAccountUsecase(repo, verifier)
		err := uc.DeleteByPublicID(ctx, pubID)
		assert.ErrorIs(t, err, domainerr.ErrNotFound)
	})
}

func TestAccountUsecase_GetByPublicIDAndList(t *testing.T) {
	ctx := context.Background()
	pubID := uuid.New()
	intID := uuid.New()

	t.Run("GetByPublicID derives balance", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockAccountRepository(ctrl)
		verifier := mocks.NewMockUserVerifier(ctrl)

		repo.EXPECT().GetByPublicID(ctx, pubID).Return(domain.Account{ID: intID, PublicID: pubID, Currency: "USD"}, nil)
		repo.EXPECT().Balance(ctx, intID).Return(int64(700), nil)

		uc := usecase.NewAccountUsecase(repo, verifier)
		acc, err := uc.GetByPublicID(ctx, pubID)
		require.NoError(t, err)
		assert.Equal(t, int64(700), acc.Balance)
	})

	t.Run("List clamps pagination", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockAccountRepository(ctrl)
		verifier := mocks.NewMockUserVerifier(ctrl)

		// page 0/size 0 -> clamps to limit 20, offset 0
		repo.EXPECT().List(ctx, int32(20), int32(0)).Return([]domain.Account{{ID: intID}}, nil)

		uc := usecase.NewAccountUsecase(repo, verifier)
		accs, err := uc.List(ctx, 0, 0)
		require.NoError(t, err)
		assert.Len(t, accs, 1)
	})

	t.Run("List with explicit page/size computes offset", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockAccountRepository(ctrl)
		verifier := mocks.NewMockUserVerifier(ctrl)

		// page 3, size 10 -> limit 10, offset 20
		repo.EXPECT().List(ctx, int32(10), int32(20)).Return([]domain.Account{}, nil)

		uc := usecase.NewAccountUsecase(repo, verifier)
		_, err := uc.List(ctx, 3, 10)
		require.NoError(t, err)
	})
}

func TestLedgerUsecase_ReadThrough(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	pid := uuid.New()
	accID := uuid.New()

	t.Run("GetEntry passes through", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		ledgerRepo := mocks.NewMockLedgerRepository(ctrl)
		accountRepo := mocks.NewMockAccountRepository(ctrl)
		sys := mocks.NewMockSystemWallets(ctrl)

		ledgerRepo.EXPECT().GetEntry(ctx, id).Return(domain.JournalEntry{ID: id}, nil)
		uc := usecase.NewLedgerUsecase(ledgerRepo, accountRepo, sys)
		e, err := uc.GetEntry(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, id, e.ID)
	})

	t.Run("GetEntryByPublicID passes through", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		ledgerRepo := mocks.NewMockLedgerRepository(ctrl)
		accountRepo := mocks.NewMockAccountRepository(ctrl)
		sys := mocks.NewMockSystemWallets(ctrl)

		ledgerRepo.EXPECT().GetEntryByPublicID(ctx, pid).Return(domain.JournalEntry{PublicID: pid}, nil)
		uc := usecase.NewLedgerUsecase(ledgerRepo, accountRepo, sys)
		e, err := uc.GetEntryByPublicID(ctx, pid)
		require.NoError(t, err)
		assert.Equal(t, pid, e.PublicID)
	})

	t.Run("Statement paginates and lists", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		ledgerRepo := mocks.NewMockLedgerRepository(ctrl)
		accountRepo := mocks.NewMockAccountRepository(ctrl)
		sys := mocks.NewMockSystemWallets(ctrl)

		ledgerRepo.EXPECT().ListAccountPostings(ctx, accID, int32(20), int32(0)).Return([]domain.Posting{
			{ID: uuid.New(), AccountID: accID, Amount: 100},
		}, nil)
		uc := usecase.NewLedgerUsecase(ledgerRepo, accountRepo, sys)
		ps, err := uc.Statement(ctx, accID, 1, 20)
		require.NoError(t, err)
		assert.Len(t, ps, 1)
	})
}

func TestAccountUsecase_BalanceByPublicID(t *testing.T) {
	ctx := context.Background()
	pubID := uuid.New()
	intID := uuid.New()

	t.Run("ok", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockAccountRepository(ctrl)
		verifier := mocks.NewMockUserVerifier(ctrl)

		repo.EXPECT().GetByPublicID(ctx, pubID).Return(domain.Account{ID: intID, PublicID: pubID}, nil)
		repo.EXPECT().Balance(ctx, intID).Return(int64(9900), nil)

		uc := usecase.NewAccountUsecase(repo, verifier)
		bal, err := uc.BalanceByPublicID(ctx, pubID)
		require.NoError(t, err)
		assert.Equal(t, int64(9900), bal)
	})

	t.Run("repo error propagates", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := mocks.NewMockAccountRepository(ctrl)
		verifier := mocks.NewMockUserVerifier(ctrl)

		repo.EXPECT().GetByPublicID(ctx, pubID).Return(domain.Account{}, errors.New("db error"))

		uc := usecase.NewAccountUsecase(repo, verifier)
		_, err := uc.BalanceByPublicID(ctx, pubID)
		assert.Error(t, err)
	})
}
