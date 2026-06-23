package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Posting is one debit or credit. It is an entity inside the JournalEntry
// aggregate and is never persisted on its own.
type Posting struct {
	ID        uuid.UUID // internal v7 only (never exposed)
	EntryID   uuid.UUID
	AccountID uuid.UUID
	Amount    int64 // debit negative, credit positive
	Currency  string
	CreatedAt time.Time
}

// JournalEntry is a balanced set of postings (the unit of double-entry).
type JournalEntry struct {
	ID             uuid.UUID // internal v7
	PublicID       uuid.UUID // external v4
	Reference      string
	Currency       string
	IdempotencyKey string
	Postings       []Posting
	CreatedAt      time.Time
}

// PostingInput is an explicit-field DTO for creating one posting. ID and
// AccountID are the app-supplied internal v7 ids.
type PostingInput struct {
	ID        uuid.UUID
	AccountID uuid.UUID
	Amount    int64
	Currency  string
}

// ConversionInput is the explicit-field DTO for the atomic two-entry FX write.
// The usecase mints all ids and resolves the system wallets before calling the
// repository.
type ConversionInput struct {
	Reference      string
	IdempotencyKey string

	OutEntryID   uuid.UUID // source-currency entry
	OutPublicID  uuid.UUID
	InEntryID    uuid.UUID // destination-currency entry
	InPublicID   uuid.UUID
	OutPostingID uuid.UUID // pre-minted posting ids (one v7 per posting)
	OutCreditID  uuid.UUID
	InDebitID    uuid.UUID
	InCreditID   uuid.UUID
	InFeeID      uuid.UUID

	FromAccountID uuid.UUID
	ToAccountID   uuid.UUID
	FromSuspense  uuid.UUID
	ToSuspense    uuid.UUID
	FeeIncome     uuid.UUID
	FromCurrency  string
	ToCurrency    string

	GrossIn int64 // source minor units, debited from the user
	NetOut  int64 // dest minor units, credited to the user
	FeeOut  int64 // dest minor units, credited to fee-income
}

// LedgerRepository writes and reads the double-entry journal.
type LedgerRepository interface {
	// PostEntry writes the entry + all postings atomically. It takes a FOR UPDATE
	// lock on each debited account and enforces active-status and a non-negative
	// resulting balance inside the tx, returning ErrAccountNotActive /
	// ErrInsufficientFunds / ErrConflict as appropriate.
	PostEntry(ctx context.Context, id, publicID uuid.UUID, reference, currency, idempotencyKey string, postings []PostingInput) (JournalEntry, error)
	GetEntry(ctx context.Context, id uuid.UUID) (JournalEntry, error)
	GetEntryByPublicID(ctx context.Context, publicID uuid.UUID) (JournalEntry, error)
	GetEntryByIdempotencyKey(ctx context.Context, key string) (JournalEntry, error)
	ListAccountPostings(ctx context.Context, accountID uuid.UUID, limit, offset int32) ([]Posting, error)
	// PostConversion writes the two balanced single-currency entries atomically.
	PostConversion(ctx context.Context, in ConversionInput) error
}

// ConversionRequest is what the Exchange service asks accounting to commit.
type ConversionRequest struct {
	Reference      string
	IdempotencyKey string
	FromAccountID  uuid.UUID
	ToAccountID    uuid.UUID
	GrossIn        int64
	NetOut         int64
	FeeOut         int64
}

// ConversionResult returns the public ids of the two entries written.
type ConversionResult struct {
	OutEntryPublicID uuid.UUID
	InEntryPublicID  uuid.UUID
}

// LedgerUsecase is the business-logic port for the journal.
type LedgerUsecase interface {
	PostEntry(ctx context.Context, reference, idempotencyKey string, postings []PostingInput) (JournalEntry, error)
	GetEntry(ctx context.Context, id uuid.UUID) (JournalEntry, error)
	GetEntryByPublicID(ctx context.Context, publicID uuid.UUID) (JournalEntry, error)
	Statement(ctx context.Context, accountID uuid.UUID, page, size int32) ([]Posting, error)
	PostConversion(ctx context.Context, req ConversionRequest) (ConversionResult, error)
}
