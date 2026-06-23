package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
	idpkg "github.com/aziemp66/saldo-learning-hub/pkg/id"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/domain"
)

type ledgerUsecase struct {
	repo     domain.LedgerRepository
	accounts domain.AccountRepository
	sys      domain.SystemWallets
}

// NewLedgerUsecase wires the ledger usecase. It also needs the account repo and
// system-wallet resolver to orchestrate cross-currency conversions.
func NewLedgerUsecase(repo domain.LedgerRepository, accounts domain.AccountRepository, sys domain.SystemWallets) domain.LedgerUsecase {
	return &ledgerUsecase{repo: repo, accounts: accounts, sys: sys}
}

// PostEntry enforces the double-entry invariant before writing: at least two
// postings, a single currency, and sum(amount)==0. It replays a prior result on
// an idempotency-key hit and mints all internal v7 ids.
func (u *ledgerUsecase) PostEntry(ctx context.Context, reference, idempotencyKey string, postings []domain.PostingInput) (domain.JournalEntry, error) {
	if len(postings) < 2 {
		return domain.JournalEntry{}, domainerr.ErrUnbalancedEntry
	}
	currency := postings[0].Currency
	var sum int64
	for i := range postings {
		if postings[i].Currency != currency {
			return domain.JournalEntry{}, domainerr.ErrCurrencyMismatch
		}
		sum += postings[i].Amount
		postings[i].ID = idpkg.NewInternal() // v7 id per posting (internal only)
	}
	if sum != 0 {
		return domain.JournalEntry{}, domainerr.ErrUnbalancedEntry
	}

	// Idempotency: replay the stored entry on a key hit (no second posting).
	if idempotencyKey != "" {
		if prior, err := u.repo.GetEntryByIdempotencyKey(ctx, idempotencyKey); err == nil {
			return prior, nil
		} else if !errors.Is(err, domainerr.ErrNotFound) {
			return domain.JournalEntry{}, err
		}
	}

	return u.repo.PostEntry(ctx, idpkg.NewInternal(), idpkg.NewPublic(), reference, currency, idempotencyKey, postings)
}

func (u *ledgerUsecase) GetEntry(ctx context.Context, id uuid.UUID) (domain.JournalEntry, error) {
	return u.repo.GetEntry(ctx, id)
}

func (u *ledgerUsecase) GetEntryByPublicID(ctx context.Context, publicID uuid.UUID) (domain.JournalEntry, error) {
	return u.repo.GetEntryByPublicID(ctx, publicID)
}

func (u *ledgerUsecase) Statement(ctx context.Context, accountID uuid.UUID, page, size int32) ([]domain.Posting, error) {
	limit, offset := paginate(page, size)
	return u.repo.ListAccountPostings(ctx, accountID, limit, offset)
}

// PostConversion resolves the two wallets' currencies and the per-currency system
// wallets, mints all ids, and delegates the atomic two-entry write to the repo.
// The caller (Exchange) has already priced the amounts; fee policy stays private
// to Exchange.
func (u *ledgerUsecase) PostConversion(ctx context.Context, req domain.ConversionRequest) (domain.ConversionResult, error) {
	from, err := u.accounts.GetByID(ctx, req.FromAccountID)
	if err != nil {
		return domain.ConversionResult{}, err
	}
	to, err := u.accounts.GetByID(ctx, req.ToAccountID)
	if err != nil {
		return domain.ConversionResult{}, err
	}
	if from.Currency == to.Currency {
		return domain.ConversionResult{}, domainerr.ErrCurrencyMismatch
	}

	fromSus, ok1 := u.sys.Suspense(from.Currency)
	toSus, ok2 := u.sys.Suspense(to.Currency)
	feeAcc, ok3 := u.sys.FeeIncome(to.Currency)
	if !ok1 || !ok2 || !ok3 {
		return domain.ConversionResult{}, domainerr.ErrInvalidCurrency
	}

	// Idempotency replay on the conversion key (keyed to the OUT entry).
	if req.IdempotencyKey != "" {
		if prior, err := u.repo.GetEntryByIdempotencyKey(ctx, req.IdempotencyKey); err == nil {
			return domain.ConversionResult{OutEntryPublicID: prior.PublicID}, nil
		} else if !errors.Is(err, domainerr.ErrNotFound) {
			return domain.ConversionResult{}, err
		}
	}

	in := domain.ConversionInput{
		Reference: req.Reference, IdempotencyKey: req.IdempotencyKey,
		OutEntryID: idpkg.NewInternal(), OutPublicID: idpkg.NewPublic(),
		InEntryID: idpkg.NewInternal(), InPublicID: idpkg.NewPublic(),
		OutPostingID: idpkg.NewInternal(), OutCreditID: idpkg.NewInternal(),
		InDebitID: idpkg.NewInternal(), InCreditID: idpkg.NewInternal(), InFeeID: idpkg.NewInternal(),
		FromAccountID: from.ID, ToAccountID: to.ID,
		FromSuspense: fromSus, ToSuspense: toSus, FeeIncome: feeAcc,
		FromCurrency: from.Currency, ToCurrency: to.Currency,
		GrossIn: req.GrossIn, NetOut: req.NetOut, FeeOut: req.FeeOut,
	}
	if err := u.repo.PostConversion(ctx, in); err != nil {
		return domain.ConversionResult{}, err
	}
	return domain.ConversionResult{OutEntryPublicID: in.OutPublicID, InEntryPublicID: in.InPublicID}, nil
}
