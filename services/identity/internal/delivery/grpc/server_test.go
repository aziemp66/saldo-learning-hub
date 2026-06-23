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

	identityv1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/identity"
	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
	"github.com/aziemp66/saldo-learning-hub/services/identity/internal/domain"
	deliverygrpc "github.com/aziemp66/saldo-learning-hub/services/identity/internal/delivery/grpc"
	"github.com/aziemp66/saldo-learning-hub/services/identity/internal/mocks"
)

func TestServer_CreateUser(t *testing.T) {
	t.Run("creates and returns public id", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockUserUsecase(ctrl)
		id, pid := uuid.New(), uuid.New()
		uc.EXPECT().Create(gomock.Any(), "a@x.com", "Azie").
			Return(domain.User{ID: id, PublicID: pid, Email: "a@x.com", FullName: "Azie"}, nil)

		srv := deliverygrpc.NewServer(uc)
		resp, err := srv.CreateUser(context.Background(), &identityv1.CreateUserRequest{Email: "a@x.com", FullName: "Azie"})
		require.NoError(t, err)
		assert.Equal(t, pid.String(), resp.GetPublicId())
	})

	t.Run("rejects missing fields with InvalidArgument", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockUserUsecase(ctrl) // no call expected
		srv := deliverygrpc.NewServer(uc)
		_, err := srv.CreateUser(context.Background(), &identityv1.CreateUserRequest{Email: ""})
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})
}

func TestServer_GetUserByPublicID_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mocks.NewMockUserUsecase(ctrl)
	pid := uuid.New()
	uc.EXPECT().GetByPublicID(gomock.Any(), pid).Return(domain.User{}, domainerr.ErrNotFound)

	srv := deliverygrpc.NewServer(uc)
	_, err := srv.GetUserByPublicID(context.Background(), &identityv1.GetUserByPublicIDRequest{PublicId: pid.String()})
	assert.Equal(t, codes.NotFound, status.Code(err))
}

func TestServer_GetUser_InvalidID(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mocks.NewMockUserUsecase(ctrl)
	srv := deliverygrpc.NewServer(uc)
	_, err := srv.GetUser(context.Background(), &identityv1.GetUserRequest{Id: "not-a-uuid"})
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}
