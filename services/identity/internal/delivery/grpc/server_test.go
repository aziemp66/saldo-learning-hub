package grpc_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	identityv1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/identity"
	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
	deliverygrpc "github.com/aziemp66/saldo-learning-hub/services/identity/internal/delivery/grpc"
	"github.com/aziemp66/saldo-learning-hub/services/identity/internal/domain"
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

func TestServer_GetUser_OK(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mocks.NewMockUserUsecase(ctrl)
	id, pid := uuid.New(), uuid.New()
	uc.EXPECT().Get(gomock.Any(), id).Return(domain.User{ID: id, PublicID: pid, Email: "a@x.com"}, nil)

	srv := deliverygrpc.NewServer(uc)
	resp, err := srv.GetUser(context.Background(), &identityv1.GetUserRequest{Id: id.String()})
	require.NoError(t, err)
	assert.Equal(t, pid.String(), resp.GetPublicId())
}

func TestServer_GetUserByPublicID_OK(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mocks.NewMockUserUsecase(ctrl)
	pid := uuid.New()
	uc.EXPECT().GetByPublicID(gomock.Any(), pid).Return(domain.User{PublicID: pid, Email: "a@x.com"}, nil)

	srv := deliverygrpc.NewServer(uc)
	resp, err := srv.GetUserByPublicID(context.Background(), &identityv1.GetUserByPublicIDRequest{PublicId: pid.String()})
	require.NoError(t, err)
	assert.Equal(t, "a@x.com", resp.GetEmail())
}

func TestServer_GetUserByPublicID_InvalidID(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mocks.NewMockUserUsecase(ctrl)
	srv := deliverygrpc.NewServer(uc)
	_, err := srv.GetUserByPublicID(context.Background(), &identityv1.GetUserByPublicIDRequest{PublicId: "bad"})
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestServer_ListUsers(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockUserUsecase(ctrl)
		uc.EXPECT().List(gomock.Any(), int32(1), int32(20)).Return([]domain.User{
			{ID: uuid.New(), Email: "a@x.com"}, {ID: uuid.New(), Email: "b@x.com"},
		}, nil)

		srv := deliverygrpc.NewServer(uc)
		resp, err := srv.ListUsers(context.Background(), &identityv1.ListUsersRequest{Page: 1, Size: 20})
		require.NoError(t, err)
		assert.Len(t, resp.GetUsers(), 2)
	})

	t.Run("usecase error → Internal", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockUserUsecase(ctrl)
		uc.EXPECT().List(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("boom"))

		srv := deliverygrpc.NewServer(uc)
		_, err := srv.ListUsers(context.Background(), &identityv1.ListUsersRequest{})
		assert.Equal(t, codes.Internal, status.Code(err))
	})
}

func TestServer_UpdateUser(t *testing.T) {
	id := uuid.New()

	t.Run("ok", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockUserUsecase(ctrl)
		uc.EXPECT().Rename(gomock.Any(), id, "New Name").Return(domain.User{ID: id, FullName: "New Name"}, nil)

		srv := deliverygrpc.NewServer(uc)
		resp, err := srv.UpdateUser(context.Background(), &identityv1.UpdateUserRequest{Id: id.String(), FullName: "New Name"})
		require.NoError(t, err)
		assert.Equal(t, "New Name", resp.GetFullName())
	})

	t.Run("invalid id → InvalidArgument", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockUserUsecase(ctrl)
		srv := deliverygrpc.NewServer(uc)
		_, err := srv.UpdateUser(context.Background(), &identityv1.UpdateUserRequest{Id: "bad", FullName: "X"})
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("empty full_name → InvalidArgument", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockUserUsecase(ctrl)
		srv := deliverygrpc.NewServer(uc)
		_, err := srv.UpdateUser(context.Background(), &identityv1.UpdateUserRequest{Id: id.String(), FullName: ""})
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("not found → NotFound", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockUserUsecase(ctrl)
		uc.EXPECT().Rename(gomock.Any(), id, "X").Return(domain.User{}, domainerr.ErrNotFound)
		srv := deliverygrpc.NewServer(uc)
		_, err := srv.UpdateUser(context.Background(), &identityv1.UpdateUserRequest{Id: id.String(), FullName: "X"})
		assert.Equal(t, codes.NotFound, status.Code(err))
	})
}

func TestServer_DeleteUser(t *testing.T) {
	id := uuid.New()

	t.Run("ok", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockUserUsecase(ctrl)
		uc.EXPECT().Delete(gomock.Any(), id).Return(nil)
		srv := deliverygrpc.NewServer(uc)
		_, err := srv.DeleteUser(context.Background(), &identityv1.DeleteUserRequest{Id: id.String()})
		require.NoError(t, err)
	})

	t.Run("invalid id → InvalidArgument", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockUserUsecase(ctrl)
		srv := deliverygrpc.NewServer(uc)
		_, err := srv.DeleteUser(context.Background(), &identityv1.DeleteUserRequest{Id: "bad"})
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("not found → NotFound", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		uc := mocks.NewMockUserUsecase(ctrl)
		uc.EXPECT().Delete(gomock.Any(), id).Return(domainerr.ErrNotFound)
		srv := deliverygrpc.NewServer(uc)
		_, err := srv.DeleteUser(context.Background(), &identityv1.DeleteUserRequest{Id: id.String()})
		assert.Equal(t, codes.NotFound, status.Code(err))
	})
}
