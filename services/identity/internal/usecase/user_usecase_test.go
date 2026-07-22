package usecase_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
	"github.com/aziemp66/saldo-learning-hub/services/identity/internal/domain"
	"github.com/aziemp66/saldo-learning-hub/services/identity/internal/mocks"
	"github.com/aziemp66/saldo-learning-hub/services/identity/internal/usecase"
)

func TestUserUsecase_Create_MintsDualIDs(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockUserRepository(ctrl)

	repo.EXPECT().
		Create(gomock.Any(), gomock.Any(), gomock.Any(), "a@x.com", "Azie").
		DoAndReturn(func(_ context.Context, id, publicID uuid.UUID, email, fullName string) (domain.User, error) {
			// internal id is v7 (time-ordered), public id is v4 (random), as designed
			assert.Equal(t, 7, int(id.Version()))
			assert.Equal(t, 4, int(publicID.Version()))
			return domain.User{ID: id, PublicID: publicID, Email: email, FullName: fullName}, nil
		})

	uc := usecase.NewUserUsecase(repo)
	u, err := uc.Create(context.Background(), "a@x.com", "Azie")
	require.NoError(t, err)
	assert.Equal(t, "a@x.com", u.Email)
}

func TestUserUsecase_Create_RejectsInvalidEmail(t *testing.T) {
	tests := []struct {
		name  string
		email string
	}{
		{"missing @", "not-an-email"},
		{"empty", ""},
		{"no domain", "azie@"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := mocks.NewMockUserRepository(ctrl) // no Create call expected

			uc := usecase.NewUserUsecase(repo)
			_, err := uc.Create(context.Background(), tt.email, "Azie")
			assert.ErrorIs(t, err, domainerr.ErrInvalidEmail)
		})
	}
}

func TestUserUsecase_Get_PropagatesNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockUserRepository(ctrl)
	id := uuid.New()
	repo.EXPECT().GetByID(gomock.Any(), id).Return(domain.User{}, domainerr.ErrNotFound)

	uc := usecase.NewUserUsecase(repo)
	_, err := uc.Get(context.Background(), id)
	assert.ErrorIs(t, err, domainerr.ErrNotFound)
}

func TestUserUsecase_GetByPublicID(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockUserRepository(ctrl)
	pid := uuid.New()
	repo.EXPECT().GetByPublicID(gomock.Any(), pid).Return(domain.User{PublicID: pid, Email: "a@x.com"}, nil)

	uc := usecase.NewUserUsecase(repo)
	u, err := uc.GetByPublicID(context.Background(), pid)
	require.NoError(t, err)
	assert.Equal(t, pid, u.PublicID)
}

func TestUserUsecase_List_ClampsPagination(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockUserRepository(ctrl)
	// page<1, size>100 -> default size 20, offset 0
	repo.EXPECT().List(gomock.Any(), int32(20), int32(0)).Return([]domain.User{}, nil)

	uc := usecase.NewUserUsecase(repo)
	_, err := uc.List(context.Background(), 0, 9999)
	require.NoError(t, err)
}

func TestUserUsecase_RenameAndDelete(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockUserRepository(ctrl)
	id := uuid.New()
	repo.EXPECT().UpdateName(gomock.Any(), id, "New").Return(domain.User{ID: id, FullName: "New"}, nil)
	repo.EXPECT().Delete(gomock.Any(), id).Return(nil)

	uc := usecase.NewUserUsecase(repo)
	u, err := uc.Rename(context.Background(), id, "New")
	require.NoError(t, err)
	assert.Equal(t, "New", u.FullName)
	assert.NoError(t, uc.Delete(context.Background(), id))
}
