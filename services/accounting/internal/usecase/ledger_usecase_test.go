package usecase_test

import (
	"context"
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

func TestLedgerUsecase_PostEntry(t *testing.T) {
	ctx := context.Background()
	accA := uuid.New()
	accB := uuid.New()

	validPostings := []domain.PostingInput{
		{AccountID: accA, Amount: -100, Currency: "USD"},
		{AccountID: accB, Amount: 100, Currency: "USD"},
	}

	t.Run("ok balanced entry", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		ledgerRepo := mocks.NewMockLedgerRepository(ctrl)
		accountRepo := mocks.NewMockAccountRepository(ctrl)
		sys := mocks.NewMockSystemWallets(ctrl)

		ledgerRepo.EXPECT().PostEntry(ctx, gomock.Any(), gomock.Any(), "ref", "USD", "", gomock.Any()).Return(domain.JournalEntry{
			ID:       uuid.New(),
			PublicID: uuid.New(),
			Currency: "USD",
			Postings: []domain.Posting{
				{AccountID: accA, Amount: -100, Currency: "USD"},
				{AccountID: accB, Amount: 100, Currency: "USD"},
			},
		}, nil)

		uc := usecase.NewLedgerUsecase(ledgerRepo, accountRepo, sys)
		entry, err := uc.PostEntry(ctx, "ref", "", validPostings)
		require.NoError(t, err)
		assert.Equal(t, "USD", entry.Currency)
	})

	t.Run("unbalanced entry rejected", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		ledgerRepo := mocks.NewMockLedgerRepository(ctrl)
		accountRepo := mocks.NewMockAccountRepository(ctrl)
		sys := mocks.NewMockSystemWallets(ctrl)

		uc := usecase.NewLedgerUsecase(ledgerRepo, accountRepo, sys)
		_, err := uc.PostEntry(ctx, "ref", "", []domain.PostingInput{
			{AccountID: accA, Amount: -100, Currency: "USD"},
			{AccountID: accB, Amount: 50, Currency: "USD"}, // sum = -50 ≠ 0
		})
		assert.ErrorIs(t, err, domainerr.ErrUnbalancedEntry)
	})

	t.Run("single posting rejected", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		ledgerRepo := mocks.NewMockLedgerRepository(ctrl)
		accountRepo := mocks.NewMockAccountRepository(ctrl)
		sys := mocks.NewMockSystemWallets(ctrl)

		uc := usecase.NewLedgerUsecase(ledgerRepo, accountRepo, sys)
		_, err := uc.PostEntry(ctx, "ref", "", []domain.PostingInput{
			{AccountID: accA, Amount: 0, Currency: "USD"},
		})
		assert.ErrorIs(t, err, domainerr.ErrUnbalancedEntry)
	})

	t.Run("currency mismatch rejected", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		ledgerRepo := mocks.NewMockLedgerRepository(ctrl)
		accountRepo := mocks.NewMockAccountRepository(ctrl)
		sys := mocks.NewMockSystemWallets(ctrl)

		uc := usecase.NewLedgerUsecase(ledgerRepo, accountRepo, sys)
		_, err := uc.PostEntry(ctx, "ref", "", []domain.PostingInput{
			{AccountID: accA, Amount: -100, Currency: "USD"},
			{AccountID: accB, Amount: 100, Currency: "EUR"}, // different currency
		})
		assert.ErrorIs(t, err, domainerr.ErrCurrencyMismatch)
	})

	t.Run("idempotency replay", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		ledgerRepo := mocks.NewMockLedgerRepository(ctrl)
		accountRepo := mocks.NewMockAccountRepository(ctrl)
		sys := mocks.NewMockSystemWallets(ctrl)

		prior := domain.JournalEntry{ID: uuid.New(), PublicID: uuid.New(), Currency: "USD"}
		ledgerRepo.EXPECT().GetEntryByIdempotencyKey(ctx, "idem-key-1").Return(prior, nil)

		uc := usecase.NewLedgerUsecase(ledgerRepo, accountRepo, sys)
		entry, err := uc.PostEntry(ctx, "ref", "idem-key-1", validPostings)
		require.NoError(t, err)
		assert.Equal(t, prior.ID, entry.ID)
	})
}

func TestLedgerUsecase_PostConversion(t *testing.T) {
	ctx := context.Background()
	fromAccID := uuid.New()
	toAccID := uuid.New()

	fromAcc := domain.Account{ID: fromAccID, Currency: "USD", Status: "active"}
	toAcc := domain.Account{ID: toAccID, Currency: "IDR", Status: "active"}

	suspenseUSD := uuid.New()
	suspenseIDR := uuid.New()
	feeIDR := uuid.New()

	req := domain.ConversionRequest{
		Reference:     "fx-ref",
		FromAccountID: fromAccID,
		ToAccountID:   toAccID,
		GrossIn:       1000,
		NetOut:        14500000,
		FeeOut:        500000,
	}

	t.Run("ok commits two entries", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		ledgerRepo := mocks.NewMockLedgerRepository(ctrl)
		accountRepo := mocks.NewMockAccountRepository(ctrl)
		sys := mocks.NewMockSystemWallets(ctrl)

		accountRepo.EXPECT().GetByID(ctx, fromAccID).Return(fromAcc, nil)
		accountRepo.EXPECT().GetByID(ctx, toAccID).Return(toAcc, nil)
		sys.EXPECT().Suspense("USD").Return(suspenseUSD, true)
		sys.EXPECT().Suspense("IDR").Return(suspenseIDR, true)
		sys.EXPECT().FeeIncome("IDR").Return(feeIDR, true)
		ledgerRepo.EXPECT().PostConversion(ctx, gomock.Any()).Return(nil)

		uc := usecase.NewLedgerUsecase(ledgerRepo, accountRepo, sys)
		res, err := uc.PostConversion(ctx, req)
		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, res.OutEntryPublicID)
		assert.NotEqual(t, uuid.Nil, res.InEntryPublicID)
	})

	t.Run("same currency rejected", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		ledgerRepo := mocks.NewMockLedgerRepository(ctrl)
		accountRepo := mocks.NewMockAccountRepository(ctrl)
		sys := mocks.NewMockSystemWallets(ctrl)

		accountRepo.EXPECT().GetByID(ctx, fromAccID).Return(fromAcc, nil)
		accountRepo.EXPECT().GetByID(ctx, toAccID).Return(domain.Account{ID: toAccID, Currency: "USD"}, nil)

		uc := usecase.NewLedgerUsecase(ledgerRepo, accountRepo, sys)
		_, err := uc.PostConversion(ctx, req)
		assert.ErrorIs(t, err, domainerr.ErrCurrencyMismatch)
	})

	t.Run("unsupported currency rejected", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		ledgerRepo := mocks.NewMockLedgerRepository(ctrl)
		accountRepo := mocks.NewMockAccountRepository(ctrl)
		sys := mocks.NewMockSystemWallets(ctrl)

		accountRepo.EXPECT().GetByID(ctx, fromAccID).Return(fromAcc, nil)
		accountRepo.EXPECT().GetByID(ctx, toAccID).Return(toAcc, nil)
		// all three system wallet lookups happen before the condition is checked
		sys.EXPECT().Suspense("USD").Return(uuid.Nil, false)
		sys.EXPECT().Suspense("IDR").Return(suspenseIDR, true)
		sys.EXPECT().FeeIncome("IDR").Return(feeIDR, true)

		uc := usecase.NewLedgerUsecase(ledgerRepo, accountRepo, sys)
		_, err := uc.PostConversion(ctx, req)
		assert.ErrorIs(t, err, domainerr.ErrInvalidCurrency)
	})

	t.Run("idempotency replay returns prior out entry", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		ledgerRepo := mocks.NewMockLedgerRepository(ctrl)
		accountRepo := mocks.NewMockAccountRepository(ctrl)
		sys := mocks.NewMockSystemWallets(ctrl)

		priorPublicID := uuid.New()
		prior := domain.JournalEntry{ID: uuid.New(), PublicID: priorPublicID, Currency: "USD"}

		accountRepo.EXPECT().GetByID(ctx, fromAccID).Return(fromAcc, nil)
		accountRepo.EXPECT().GetByID(ctx, toAccID).Return(toAcc, nil)
		sys.EXPECT().Suspense("USD").Return(suspenseUSD, true)
		sys.EXPECT().Suspense("IDR").Return(suspenseIDR, true)
		sys.EXPECT().FeeIncome("IDR").Return(feeIDR, true)
		ledgerRepo.EXPECT().GetEntryByIdempotencyKey(ctx, "idem-conv-1").Return(prior, nil)

		reqWithKey := req
		reqWithKey.IdempotencyKey = "idem-conv-1"

		uc := usecase.NewLedgerUsecase(ledgerRepo, accountRepo, sys)
		res, err := uc.PostConversion(ctx, reqWithKey)
		require.NoError(t, err)
		assert.Equal(t, priorPublicID, res.OutEntryPublicID)
	})
}
