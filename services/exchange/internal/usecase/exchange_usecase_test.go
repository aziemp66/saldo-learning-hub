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
	"github.com/aziemp66/saldo-learning-hub/services/exchange/internal/domain"
	"github.com/aziemp66/saldo-learning-hub/services/exchange/internal/mocks"
	"github.com/aziemp66/saldo-learning-hub/services/exchange/internal/usecase"
)

func TestExchangeUsecase_Quote(t *testing.T) {
	ctx := context.Background()

	t.Run("USD to IDR across exponents", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		rates := mocks.NewMockRateRepository(ctrl)
		poster := mocks.NewMockConversionPoster(ctrl)

		// 1 USD = 15500 IDR; convert 10.00 USD (1000 minor, exp 2) -> IDR (exp 0).
		rates.EXPECT().GetLatest(ctx, "USD", "IDR").Return(domain.Rate{Base: "USD", Quote: "IDR", Rate: 15500}, nil)

		uc := usecase.NewExchangeUsecase(rates, poster)
		q, err := uc.Quote(ctx, "USD", "IDR", 1000)
		require.NoError(t, err)
		// grossOut = 1000 * 15500 * 10^(0-2) = 155000 IDR
		// fee = ceil(155000 * 150/10000) = 2325; net = 152675
		assert.Equal(t, int64(1000), q.GrossIn)
		assert.Equal(t, int64(2325), q.FeeOut)
		assert.Equal(t, int64(152675), q.NetOut)
		assert.InDelta(t, 15500.0, q.Rate, 0.0001)
	})

	t.Run("same-exponent USD to EUR", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		rates := mocks.NewMockRateRepository(ctrl)
		poster := mocks.NewMockConversionPoster(ctrl)

		rates.EXPECT().GetLatest(ctx, "USD", "EUR").Return(domain.Rate{Base: "USD", Quote: "EUR", Rate: 0.9}, nil)

		uc := usecase.NewExchangeUsecase(rates, poster)
		q, err := uc.Quote(ctx, "USD", "EUR", 10000) // 100.00 USD
		require.NoError(t, err)
		// grossOut = 10000 * 0.9 = 9000; fee = ceil(135) = 135; net = 8865
		assert.Equal(t, int64(135), q.FeeOut)
		assert.Equal(t, int64(8865), q.NetOut)
	})

	t.Run("fee rounds up (ceil) on a fractional sub-unit", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		rates := mocks.NewMockRateRepository(ctrl)
		poster := mocks.NewMockConversionPoster(ctrl)

		rates.EXPECT().GetLatest(ctx, "USD", "EUR").Return(domain.Rate{Base: "USD", Quote: "EUR", Rate: 1.0}, nil)

		uc := usecase.NewExchangeUsecase(rates, poster)
		q, err := uc.Quote(ctx, "USD", "EUR", 333)
		require.NoError(t, err)
		// grossOut = 333; fee = ceil(333*150/10000) = ceil(4.995) = 5; net = 328
		assert.Equal(t, int64(5), q.FeeOut)
		assert.Equal(t, int64(328), q.NetOut)
	})

	t.Run("same currency rejected", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		rates := mocks.NewMockRateRepository(ctrl)
		poster := mocks.NewMockConversionPoster(ctrl)

		uc := usecase.NewExchangeUsecase(rates, poster)
		_, err := uc.Quote(ctx, "USD", "USD", 1000)
		assert.ErrorIs(t, err, domain.ErrSameCurrency)
	})

	t.Run("invalid currency rejected", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		rates := mocks.NewMockRateRepository(ctrl)
		poster := mocks.NewMockConversionPoster(ctrl)

		uc := usecase.NewExchangeUsecase(rates, poster)
		_, err := uc.Quote(ctx, "USD", "XXX", 1000)
		assert.ErrorIs(t, err, domainerr.ErrInvalidCurrency)
	})

	t.Run("fails closed when rate is unavailable", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		rates := mocks.NewMockRateRepository(ctrl)
		poster := mocks.NewMockConversionPoster(ctrl)

		rates.EXPECT().GetLatest(ctx, "USD", "IDR").Return(domain.Rate{}, domainerr.ErrNotFound)

		uc := usecase.NewExchangeUsecase(rates, poster)
		_, err := uc.Quote(ctx, "USD", "IDR", 1000)
		assert.ErrorIs(t, err, domain.ErrRateUnavailable)
	})

	t.Run("fails closed on a non-positive rate", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		rates := mocks.NewMockRateRepository(ctrl)
		poster := mocks.NewMockConversionPoster(ctrl)

		rates.EXPECT().GetLatest(ctx, "USD", "IDR").Return(domain.Rate{Base: "USD", Quote: "IDR", Rate: 0}, nil)

		uc := usecase.NewExchangeUsecase(rates, poster)
		_, err := uc.Quote(ctx, "USD", "IDR", 1000)
		assert.ErrorIs(t, err, domain.ErrRateUnavailable)
	})

	t.Run("non-positive amount rejected", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		rates := mocks.NewMockRateRepository(ctrl)
		poster := mocks.NewMockConversionPoster(ctrl)

		uc := usecase.NewExchangeUsecase(rates, poster)
		_, err := uc.Quote(ctx, "USD", "IDR", 0)
		assert.ErrorIs(t, err, domainerr.ErrInvalidCurrency)
	})

	t.Run("dust amount that converts to zero is refused", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		rates := mocks.NewMockRateRepository(ctrl)
		poster := mocks.NewMockConversionPoster(ctrl)

		// 1 IDR (exp 0) -> USD (exp 2) at a tiny rate rounds to 0 dest minor units.
		rates.EXPECT().GetLatest(ctx, "IDR", "USD").Return(domain.Rate{Base: "IDR", Quote: "USD", Rate: 0.00006}, nil)

		uc := usecase.NewExchangeUsecase(rates, poster)
		_, err := uc.Quote(ctx, "IDR", "USD", 1)
		assert.ErrorIs(t, err, domain.ErrRateUnavailable)
	})

	t.Run("fee consuming the whole amount is refused", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		rates := mocks.NewMockRateRepository(ctrl)
		poster := mocks.NewMockConversionPoster(ctrl)

		// grossOut = 1; fee = ceil(1*50/10000) = 1; net = 0 -> refuse.
		rates.EXPECT().GetLatest(ctx, "USD", "EUR").Return(domain.Rate{Base: "USD", Quote: "EUR", Rate: 1.0}, nil)

		uc := usecase.NewExchangeUsecase(rates, poster)
		_, err := uc.Quote(ctx, "USD", "EUR", 1)
		assert.ErrorIs(t, err, domain.ErrRateUnavailable)
	})

	t.Run("rate repo error (non-NotFound) propagates", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		rates := mocks.NewMockRateRepository(ctrl)
		poster := mocks.NewMockConversionPoster(ctrl)

		rates.EXPECT().GetLatest(ctx, "USD", "IDR").Return(domain.Rate{}, errors.New("db down"))

		uc := usecase.NewExchangeUsecase(rates, poster)
		_, err := uc.Quote(ctx, "USD", "IDR", 1000)
		assert.Error(t, err)
		assert.NotErrorIs(t, err, domain.ErrRateUnavailable)
	})
}

func TestExchangeUsecase_Convert(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	fromPID := uuid.New()
	toPID := uuid.New()
	fromInternal := uuid.New()
	toInternal := uuid.New()

	req := domain.ConvertRequest{
		UserID:              userID,
		FromAccountPublicID: fromPID,
		ToAccountPublicID:   toPID,
		Amount:              1000,
		IdempotencyKey:      "idem-1",
	}

	t.Run("ok prices and delegates the posting", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		rates := mocks.NewMockRateRepository(ctrl)
		poster := mocks.NewMockConversionPoster(ctrl)

		poster.EXPECT().GetWallet(ctx, fromPID).Return(domain.WalletInfo{
			InternalID: fromInternal, UserID: userID, Currency: "USD", Status: "active",
		}, nil)
		poster.EXPECT().GetWallet(ctx, toPID).Return(domain.WalletInfo{
			InternalID: toInternal, UserID: userID, Currency: "IDR", Status: "active",
		}, nil)
		rates.EXPECT().GetLatest(ctx, "USD", "IDR").Return(domain.Rate{Base: "USD", Quote: "IDR", Rate: 15500}, nil)
		poster.EXPECT().PostConversion(ctx, gomock.Any()).DoAndReturn(
			func(_ context.Context, in domain.PostConversionInput) (domain.PostConversionResult, error) {
				assert.Equal(t, fromInternal, in.FromAccountID)
				assert.Equal(t, toInternal, in.ToAccountID)
				assert.Equal(t, int64(1000), in.GrossIn)
				assert.Equal(t, int64(152675), in.NetOut)
				assert.Equal(t, int64(2325), in.FeeOut)
				assert.Equal(t, "idem-1", in.IdempotencyKey)
				return domain.PostConversionResult{OutEntryPublicID: "out", InEntryPublicID: "in"}, nil
			})

		uc := usecase.NewExchangeUsecase(rates, poster)
		q, err := uc.Convert(ctx, req)
		require.NoError(t, err)
		assert.Equal(t, int64(152675), q.NetOut)
	})

	t.Run("wallet not owned by user rejected", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		rates := mocks.NewMockRateRepository(ctrl)
		poster := mocks.NewMockConversionPoster(ctrl)

		otherUser := uuid.New()
		poster.EXPECT().GetWallet(ctx, fromPID).Return(domain.WalletInfo{
			InternalID: fromInternal, UserID: otherUser, Currency: "USD", Status: "active",
		}, nil)
		poster.EXPECT().GetWallet(ctx, toPID).Return(domain.WalletInfo{
			InternalID: toInternal, UserID: userID, Currency: "IDR", Status: "active",
		}, nil)

		uc := usecase.NewExchangeUsecase(rates, poster)
		_, err := uc.Convert(ctx, req)
		assert.ErrorIs(t, err, domain.ErrNotOwner)
	})

	t.Run("same-currency wallets rejected", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		rates := mocks.NewMockRateRepository(ctrl)
		poster := mocks.NewMockConversionPoster(ctrl)

		poster.EXPECT().GetWallet(ctx, fromPID).Return(domain.WalletInfo{
			InternalID: fromInternal, UserID: userID, Currency: "USD", Status: "active",
		}, nil)
		poster.EXPECT().GetWallet(ctx, toPID).Return(domain.WalletInfo{
			InternalID: toInternal, UserID: userID, Currency: "USD", Status: "active",
		}, nil)

		uc := usecase.NewExchangeUsecase(rates, poster)
		_, err := uc.Convert(ctx, req)
		assert.ErrorIs(t, err, domain.ErrSameCurrency)
	})

	t.Run("wallet lookup error propagates", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		rates := mocks.NewMockRateRepository(ctrl)
		poster := mocks.NewMockConversionPoster(ctrl)

		poster.EXPECT().GetWallet(ctx, fromPID).Return(domain.WalletInfo{}, domainerr.ErrNotFound)

		uc := usecase.NewExchangeUsecase(rates, poster)
		_, err := uc.Convert(ctx, req)
		assert.ErrorIs(t, err, domainerr.ErrNotFound)
	})

	t.Run("second wallet lookup error propagates", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		rates := mocks.NewMockRateRepository(ctrl)
		poster := mocks.NewMockConversionPoster(ctrl)

		poster.EXPECT().GetWallet(ctx, fromPID).Return(domain.WalletInfo{InternalID: fromInternal, UserID: userID, Currency: "USD"}, nil)
		poster.EXPECT().GetWallet(ctx, toPID).Return(domain.WalletInfo{}, domainerr.ErrNotFound)

		uc := usecase.NewExchangeUsecase(rates, poster)
		_, err := uc.Convert(ctx, req)
		assert.ErrorIs(t, err, domainerr.ErrNotFound)
	})

	t.Run("quote failure (rate unavailable) propagates without posting", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		rates := mocks.NewMockRateRepository(ctrl)
		poster := mocks.NewMockConversionPoster(ctrl)

		poster.EXPECT().GetWallet(ctx, fromPID).Return(domain.WalletInfo{InternalID: fromInternal, UserID: userID, Currency: "USD"}, nil)
		poster.EXPECT().GetWallet(ctx, toPID).Return(domain.WalletInfo{InternalID: toInternal, UserID: userID, Currency: "IDR"}, nil)
		rates.EXPECT().GetLatest(ctx, "USD", "IDR").Return(domain.Rate{}, domainerr.ErrNotFound)
		// No PostConversion call expected.

		uc := usecase.NewExchangeUsecase(rates, poster)
		_, err := uc.Convert(ctx, req)
		assert.ErrorIs(t, err, domain.ErrRateUnavailable)
	})

	t.Run("posting failure propagates", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		rates := mocks.NewMockRateRepository(ctrl)
		poster := mocks.NewMockConversionPoster(ctrl)

		poster.EXPECT().GetWallet(ctx, fromPID).Return(domain.WalletInfo{InternalID: fromInternal, UserID: userID, Currency: "USD"}, nil)
		poster.EXPECT().GetWallet(ctx, toPID).Return(domain.WalletInfo{InternalID: toInternal, UserID: userID, Currency: "IDR"}, nil)
		rates.EXPECT().GetLatest(ctx, "USD", "IDR").Return(domain.Rate{Base: "USD", Quote: "IDR", Rate: 15500}, nil)
		poster.EXPECT().PostConversion(ctx, gomock.Any()).Return(domain.PostConversionResult{}, domainerr.ErrInsufficientFunds)

		uc := usecase.NewExchangeUsecase(rates, poster)
		_, err := uc.Convert(ctx, req)
		assert.ErrorIs(t, err, domainerr.ErrInsufficientFunds)
	})
}
