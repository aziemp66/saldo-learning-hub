package grpc_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	exchangev1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/exchange"
	"github.com/aziemp66/saldo-learning-hub/services/exchange/internal/delivery/grpc"
	"github.com/aziemp66/saldo-learning-hub/services/exchange/internal/domain"
	"github.com/aziemp66/saldo-learning-hub/services/exchange/internal/mocks"
)

func TestServer_Quote(t *testing.T) {
	ctx := context.Background()

	t.Run("ok", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockExchangeUsecase(ctrl)
		uc.EXPECT().Quote(ctx, "USD", "IDR", int64(1000)).Return(domain.Quote{
			From: "USD", To: "IDR", GrossIn: 1000, NetOut: 154225, FeeOut: 775, Rate: 15500,
		}, nil)

		srv := grpc.NewServer(uc)
		resp, err := srv.Quote(ctx, &exchangev1.QuoteRequest{From: "USD", To: "IDR", Amount: 1000})
		require.NoError(t, err)
		assert.Equal(t, int64(154225), resp.NetOut)
		assert.Equal(t, int64(775), resp.FeeOut)
	})

	t.Run("rate unavailable → FailedPrecondition", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockExchangeUsecase(ctrl)
		uc.EXPECT().Quote(ctx, "USD", "IDR", int64(1000)).Return(domain.Quote{}, domain.ErrRateUnavailable)

		srv := grpc.NewServer(uc)
		_, err := srv.Quote(ctx, &exchangev1.QuoteRequest{From: "USD", To: "IDR", Amount: 1000})
		require.Error(t, err)
		assert.Equal(t, codes.FailedPrecondition, status.Code(err))
	})

	t.Run("same currency → InvalidArgument", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockExchangeUsecase(ctrl)
		uc.EXPECT().Quote(ctx, "USD", "USD", int64(1000)).Return(domain.Quote{}, domain.ErrSameCurrency)

		srv := grpc.NewServer(uc)
		_, err := srv.Quote(ctx, &exchangev1.QuoteRequest{From: "USD", To: "USD", Amount: 1000})
		require.Error(t, err)
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})
}

func TestServer_Convert(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	fromPID := uuid.New()
	toPID := uuid.New()

	t.Run("ok", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockExchangeUsecase(ctrl)
		uc.EXPECT().Convert(ctx, gomock.Any()).Return(domain.Quote{
			From: "USD", To: "IDR", GrossIn: 1000, NetOut: 154225, FeeOut: 775, Rate: 15500,
		}, nil)

		srv := grpc.NewServer(uc)
		resp, err := srv.Convert(ctx, &exchangev1.ConvertRequest{
			UserId:              userID.String(),
			FromAccountPublicId: fromPID.String(),
			ToAccountPublicId:   toPID.String(),
			Amount:              1000,
			IdempotencyKey:      "idem-1",
		})
		require.NoError(t, err)
		assert.Equal(t, int64(154225), resp.NetOut)
	})

	t.Run("invalid user_id → InvalidArgument", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockExchangeUsecase(ctrl)

		srv := grpc.NewServer(uc)
		_, err := srv.Convert(ctx, &exchangev1.ConvertRequest{
			UserId:              "bad",
			FromAccountPublicId: fromPID.String(),
			ToAccountPublicId:   toPID.String(),
			Amount:              1000,
		})
		require.Error(t, err)
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("not owner → PermissionDenied", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockExchangeUsecase(ctrl)
		uc.EXPECT().Convert(ctx, gomock.Any()).Return(domain.Quote{}, domain.ErrNotOwner)

		srv := grpc.NewServer(uc)
		_, err := srv.Convert(ctx, &exchangev1.ConvertRequest{
			UserId:              userID.String(),
			FromAccountPublicId: fromPID.String(),
			ToAccountPublicId:   toPID.String(),
			Amount:              1000,
		})
		require.Error(t, err)
		assert.Equal(t, codes.PermissionDenied, status.Code(err))
	})

	t.Run("invalid from_account_public_id → InvalidArgument", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockExchangeUsecase(ctrl)
		srv := grpc.NewServer(uc)
		_, err := srv.Convert(ctx, &exchangev1.ConvertRequest{
			UserId:              userID.String(),
			FromAccountPublicId: "bad",
			ToAccountPublicId:   toPID.String(),
			Amount:              1000,
		})
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("invalid to_account_public_id → InvalidArgument", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockExchangeUsecase(ctrl)
		srv := grpc.NewServer(uc)
		_, err := srv.Convert(ctx, &exchangev1.ConvertRequest{
			UserId:              userID.String(),
			FromAccountPublicId: fromPID.String(),
			ToAccountPublicId:   "bad",
			Amount:              1000,
		})
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})
}
