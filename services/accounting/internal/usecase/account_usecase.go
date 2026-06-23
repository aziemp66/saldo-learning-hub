// Package usecase holds the Accounting business logic: wallet lifecycle (with
// gRPC user verification) and the double-entry ledger invariants.
package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
	idpkg "github.com/aziemp66/saldo-learning-hub/pkg/id"
	"github.com/aziemp66/saldo-learning-hub/pkg/money"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/domain"
)

type accountUsecase struct {
	repo     domain.AccountRepository
	verifier domain.UserVerifier
}

// NewAccountUsecase wires the account usecase to its repo and the identity port.
func NewAccountUsecase(repo domain.AccountRepository, verifier domain.UserVerifier) domain.AccountUsecase {
	return &accountUsecase{repo: repo, verifier: verifier}
}

// Create opens a wallet in a fixed currency after verifying the owner exists in
// the Identity service over gRPC (the dropped cross-DB FK). Currency is
// immutable afterwards.
func (u *accountUsecase) Create(ctx context.Context, userPublicID uuid.UUID, currency string) (domain.Account, error) {
	if !money.IsValid(currency) {
		return domain.Account{}, domainerr.ErrInvalidCurrency
	}
	internalUserID, err := u.verifier.ResolveUser(ctx, userPublicID)
	if err != nil {
		return domain.Account{}, err // ErrNotFound -> FailedPrecondition at the edge
	}
	return u.repo.Create(ctx, idpkg.NewInternal(), idpkg.NewPublic(), internalUserID, currency)
}

func (u *accountUsecase) Get(ctx context.Context, id uuid.UUID) (domain.Account, error) {
	acc, err := u.repo.GetByID(ctx, id)
	return u.withBalance(ctx, acc, err)
}

func (u *accountUsecase) GetByPublicID(ctx context.Context, publicID uuid.UUID) (domain.Account, error) {
	acc, err := u.repo.GetByPublicID(ctx, publicID)
	return u.withBalance(ctx, acc, err)
}

func (u *accountUsecase) withBalance(ctx context.Context, acc domain.Account, err error) (domain.Account, error) {
	if err != nil {
		return domain.Account{}, err
	}
	acc.Balance, err = u.repo.Balance(ctx, acc.ID) // derive from postings
	return acc, err
}

func (u *accountUsecase) List(ctx context.Context, page, size int32) ([]domain.Account, error) {
	limit, offset := paginate(page, size)
	return u.repo.List(ctx, limit, offset)
}

func (u *accountUsecase) ListByUserPublicID(ctx context.Context, userPublicID uuid.UUID, page, size int32) ([]domain.Account, error) {
	internalUserID, err := u.verifier.ResolveUser(ctx, userPublicID)
	if err != nil {
		return nil, err
	}
	limit, offset := paginate(page, size)
	return u.repo.ListByUser(ctx, internalUserID, limit, offset)
}

func (u *accountUsecase) DeleteByPublicID(ctx context.Context, publicID uuid.UUID) error {
	acc, err := u.repo.GetByPublicID(ctx, publicID)
	if err != nil {
		return err
	}
	return u.repo.Delete(ctx, acc.ID)
}

func (u *accountUsecase) BalanceByPublicID(ctx context.Context, publicID uuid.UUID) (int64, error) {
	acc, err := u.repo.GetByPublicID(ctx, publicID)
	if err != nil {
		return 0, err
	}
	return u.repo.Balance(ctx, acc.ID)
}

// paginate clamps page/size and returns SQL limit/offset.
func paginate(page, size int32) (limit, offset int32) {
	if size <= 0 || size > 100 {
		size = 20
	}
	if page < 1 {
		page = 1
	}
	return size, (page - 1) * size
}
