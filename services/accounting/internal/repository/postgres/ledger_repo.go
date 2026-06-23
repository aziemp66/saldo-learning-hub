package postgres

import (
	"context"
	"errors"
	"sort"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/domain"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/platform/db/sqlcgen"
)

// ledgerRepo owns the pool so it can run multi-statement transactions: a journal
// entry plus all its postings must commit together.
type ledgerRepo struct{ pool *pgxpool.Pool }

// NewLedgerRepository builds the ledger repository.
func NewLedgerRepository(pool *pgxpool.Pool) domain.LedgerRepository {
	return &ledgerRepo{pool: pool}
}

func textKey(key string) pgtype.Text {
	if key == "" {
		return pgtype.Text{} // NULL: many entries may have no idempotency key
	}
	return pgtype.Text{String: key, Valid: true}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// guardDebits locks every account referenced by the postings (in a stable order
// to avoid deadlocks) and, for accounts whose net effect is a debit, enforces
// active status and a non-negative resulting balance -- the §13 lost-update guard.
func guardDebits(ctx context.Context, q *sqlcgen.Queries, postings []domain.PostingInput) error {
	delta := map[uuid.UUID]int64{}
	for _, p := range postings {
		delta[p.AccountID] += p.Amount
	}
	ids := make([]uuid.UUID, 0, len(delta))
	for id := range delta {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })

	for _, id := range ids {
		acc, err := q.GetAccountForUpdate(ctx, id) // row lock; serialization point
		if errors.Is(err, pgx.ErrNoRows) {
			return domainerr.ErrNotFound
		}
		if err != nil {
			return err
		}
		if acc.Status != "active" {
			return domainerr.ErrAccountNotActive
		}
		if delta[id] < 0 { // net debit -> must not overdraw
			bal, err := q.GetAccountBalance(ctx, id)
			if err != nil {
				return err
			}
			if bal+delta[id] < 0 {
				return domainerr.ErrInsufficientFunds
			}
		}
	}
	return nil
}

func (r *ledgerRepo) PostEntry(ctx context.Context, id, publicID uuid.UUID, reference, currency, idempotencyKey string, postings []domain.PostingInput) (domain.JournalEntry, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.JournalEntry{}, err
	}
	defer tx.Rollback(ctx) // no-op after commit
	q := sqlcgen.New(tx)

	if err := guardDebits(ctx, q, postings); err != nil {
		return domain.JournalEntry{}, err
	}

	entry, err := q.CreateJournalEntry(ctx, sqlcgen.CreateJournalEntryParams{
		ID: id, PublicID: publicID, Reference: reference, Currency: currency, IdempotencyKey: textKey(idempotencyKey),
	})
	if isUniqueViolation(err) {
		return domain.JournalEntry{}, domainerr.ErrConflict
	}
	if err != nil {
		return domain.JournalEntry{}, err
	}

	result := toDomainEntry(entry)
	for _, p := range postings {
		row, err := q.CreatePosting(ctx, sqlcgen.CreatePostingParams{
			ID: p.ID, EntryID: entry.ID, AccountID: p.AccountID, Amount: p.Amount, Currency: p.Currency,
		})
		if err != nil {
			return domain.JournalEntry{}, err
		}
		result.Postings = append(result.Postings, toDomainPosting(row))
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.JournalEntry{}, err
	}
	return result, nil
}

func (r *ledgerRepo) GetEntry(ctx context.Context, id uuid.UUID) (domain.JournalEntry, error) {
	return r.loadEntry(ctx, func(q *sqlcgen.Queries) (sqlcgen.JournalEntry, error) {
		return q.GetJournalEntry(ctx, id)
	})
}

func (r *ledgerRepo) GetEntryByPublicID(ctx context.Context, publicID uuid.UUID) (domain.JournalEntry, error) {
	return r.loadEntry(ctx, func(q *sqlcgen.Queries) (sqlcgen.JournalEntry, error) {
		return q.GetJournalEntryByPublicID(ctx, publicID)
	})
}

func (r *ledgerRepo) GetEntryByIdempotencyKey(ctx context.Context, key string) (domain.JournalEntry, error) {
	return r.loadEntry(ctx, func(q *sqlcgen.Queries) (sqlcgen.JournalEntry, error) {
		return q.GetJournalEntryByIdempotencyKey(ctx, textKey(key))
	})
}

func (r *ledgerRepo) loadEntry(ctx context.Context, get func(*sqlcgen.Queries) (sqlcgen.JournalEntry, error)) (domain.JournalEntry, error) {
	q := sqlcgen.New(r.pool)
	entry, err := get(q)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.JournalEntry{}, domainerr.ErrNotFound
	}
	if err != nil {
		return domain.JournalEntry{}, err
	}
	rows, err := q.ListPostingsByEntry(ctx, entry.ID)
	if err != nil {
		return domain.JournalEntry{}, err
	}
	je := toDomainEntry(entry)
	for _, row := range rows {
		je.Postings = append(je.Postings, toDomainPosting(row))
	}
	return je, nil
}

func (r *ledgerRepo) ListAccountPostings(ctx context.Context, accountID uuid.UUID, limit, offset int32) ([]domain.Posting, error) {
	q := sqlcgen.New(r.pool)
	rows, err := q.ListPostingsByAccount(ctx, sqlcgen.ListPostingsByAccountParams{AccountID: accountID, Limit: limit, Offset: offset})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Posting, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainPosting(row))
	}
	return out, nil
}

// PostConversion writes the two balanced single-currency entries atomically:
//
//	Entry OUT (source currency): debit user -gross_in, credit FX-suspense +gross_in
//	Entry IN  (dest currency):   debit FX-suspense -(net+fee), credit user +net, credit fee-income +fee
//
// Each entry sums to zero in its own currency. The source debit is guarded by a
// FOR UPDATE lock + funds/active check.
func (r *ledgerRepo) PostConversion(ctx context.Context, in domain.ConversionInput) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	q := sqlcgen.New(tx)

	// Guard the only user debit (the source wallet).
	if err := guardDebits(ctx, q, []domain.PostingInput{
		{AccountID: in.FromAccountID, Amount: -in.GrossIn},
	}); err != nil {
		return err
	}

	// Entry OUT -- source currency.
	if _, err := q.CreateJournalEntry(ctx, sqlcgen.CreateJournalEntryParams{
		ID: in.OutEntryID, PublicID: in.OutPublicID, Reference: in.Reference + ":out",
		Currency: in.FromCurrency, IdempotencyKey: textKey(in.IdempotencyKey),
	}); isUniqueViolation(err) {
		return domainerr.ErrConflict
	} else if err != nil {
		return err
	}
	if err := createPosting(ctx, q, in.OutPostingID, in.OutEntryID, in.FromAccountID, -in.GrossIn, in.FromCurrency); err != nil {
		return err
	}
	if err := createPosting(ctx, q, in.OutCreditID, in.OutEntryID, in.FromSuspense, in.GrossIn, in.FromCurrency); err != nil {
		return err
	}

	// Entry IN -- destination currency. No idempotency key (NULL); the OUT entry
	// carries the unique key that dedupes the whole conversion.
	grossOut := in.NetOut + in.FeeOut
	if _, err := q.CreateJournalEntry(ctx, sqlcgen.CreateJournalEntryParams{
		ID: in.InEntryID, PublicID: in.InPublicID, Reference: in.Reference + ":in",
		Currency: in.ToCurrency, IdempotencyKey: textKey(""),
	}); err != nil {
		return err
	}
	if err := createPosting(ctx, q, in.InDebitID, in.InEntryID, in.ToSuspense, -grossOut, in.ToCurrency); err != nil {
		return err
	}
	if err := createPosting(ctx, q, in.InCreditID, in.InEntryID, in.ToAccountID, in.NetOut, in.ToCurrency); err != nil {
		return err
	}
	if err := createPosting(ctx, q, in.InFeeID, in.InEntryID, in.FeeIncome, in.FeeOut, in.ToCurrency); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func createPosting(ctx context.Context, q *sqlcgen.Queries, id, entryID, accountID uuid.UUID, amount int64, currency string) error {
	_, err := q.CreatePosting(ctx, sqlcgen.CreatePostingParams{
		ID: id, EntryID: entryID, AccountID: accountID, Amount: amount, Currency: currency,
	})
	return err
}
