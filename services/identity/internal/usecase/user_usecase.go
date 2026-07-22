// Package usecase holds the Identity business logic. It depends only on the
// repository interface and mints ids via pkg/id.
package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
	idpkg "github.com/aziemp66/saldo-learning-hub/pkg/id"
	"github.com/aziemp66/saldo-learning-hub/pkg/validate"
	"github.com/aziemp66/saldo-learning-hub/services/identity/internal/domain"
)

type userUsecase struct{ repo domain.UserRepository }

// NewUserUsecase wires the usecase to a repository.
func NewUserUsecase(repo domain.UserRepository) domain.UserUsecase {
	return &userUsecase{repo: repo}
}

// emailInput carries the email through the shared validator's struct tags.
type emailInput struct {
	Email string `validate:"required,email"`
}

func (u *userUsecase) Create(ctx context.Context, email, fullName string) (domain.User, error) {
	// Validate the email FORMAT here (a usecase invariant), not just presence at
	// the edge. Uniqueness is enforced by the DB UNIQUE constraint, surfaced as
	// domainerr.ErrConflict by the repository.
	if err := validate.Struct(emailInput{Email: email}); err != nil {
		return domain.User{}, domainerr.ErrInvalidEmail
	}
	internalID := idpkg.NewInternal() // v7 PK
	publicID := idpkg.NewPublic()     // v4 public_id
	return u.repo.Create(ctx, internalID, publicID, email, fullName)
}

func (u *userUsecase) Get(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return u.repo.GetByID(ctx, id)
}

func (u *userUsecase) GetByPublicID(ctx context.Context, publicID uuid.UUID) (domain.User, error) {
	return u.repo.GetByPublicID(ctx, publicID)
}

func (u *userUsecase) List(ctx context.Context, page, size int32) ([]domain.User, error) {
	limit, offset := paginate(page, size)
	return u.repo.List(ctx, limit, offset)
}

func (u *userUsecase) Rename(ctx context.Context, id uuid.UUID, fullName string) (domain.User, error) {
	return u.repo.UpdateName(ctx, id, fullName)
}

func (u *userUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	return u.repo.Delete(ctx, id)
}

// paginate clamps page/size to sane bounds and returns SQL limit/offset.
func paginate(page, size int32) (limit, offset int32) {
	if size <= 0 || size > 100 {
		size = 20
	}
	if page < 1 {
		page = 1
	}
	return size, (page - 1) * size
}
