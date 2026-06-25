// Package domain holds the Exchange bounded context: the FX rate value types and
// the consumer-defined ports. Exchange owns the rate store and the private fee
// policy; the atomic ledger write is delegated to accounting over gRPC.
package domain

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// Exchange-specific sentinels (the shared ones live in pkg/domainerr).
var (
	// ErrRateUnavailable means no FX rate exists for the requested pair.
	ErrRateUnavailable = errors.New("exchange rate unavailable")
	// ErrSameCurrency means a conversion was requested between identical currencies.
	ErrSameCurrency = errors.New("source and destination currencies are the same")
	// ErrNotOwner means a wallet in the conversion is not owned by the requesting user.
	ErrNotOwner = errors.New("wallet not owned by user")
)

// Rate is a directional FX rate: 1 unit of Base buys Rate units of Quote
// (expressed in MAJOR units, e.g. 1 USD = 15500 IDR -> Rate=15500).
type Rate struct {
	Base  string
	Quote string
	Rate  float64
}

// Quote is the fully-priced result of a conversion request, in minor units.
type Quote struct {
	From    string
	To      string
	GrossIn int64   // minor units of From, debited from the user
	NetOut  int64   // minor units of To, credited to the user
	FeeOut  int64   // minor units of To, credited to fee-income
	Rate    float64 // the mid-market rate used
}

// RateRepository reads and writes the FX rate store.
type RateRepository interface {
	GetLatest(ctx context.Context, base, quote string) (Rate, error)
	Insert(ctx context.Context, id uuid.UUID, base, quote string, rate float64) (Rate, error)
}

// Wallet is the subset of an accounting Account the Exchange needs to verify
// ownership and resolve the internal id before delegating the posting.
type Wallet struct {
	InternalID uuid.UUID
	UserID     uuid.UUID
	Currency   string
	Status     string
}

// ConversionPoster is the port to accounting.PostConversion: it verifies the
// wallets and commits the two balanced single-currency entries atomically.
// (It is a gRPC client to the accounting service, not a local DB repository.)
type ConversionPoster interface {
	GetWallet(ctx context.Context, accountPublicID uuid.UUID) (Wallet, error)
	PostConversion(ctx context.Context, in PostConversionInput) (PostConversionResult, error)
}

// PostConversionInput is what Exchange asks accounting to commit. Account ids are
// the INTERNAL v7 ids Exchange has already resolved via GetWallet.
type PostConversionInput struct {
	Reference      string
	IdempotencyKey string
	FromAccountID  uuid.UUID
	ToAccountID    uuid.UUID
	GrossIn        int64
	NetOut         int64
	FeeOut         int64
}

// PostConversionResult carries the public ids of the two entries written.
type PostConversionResult struct {
	OutEntryPublicID string
	InEntryPublicID  string
}

// ConvertRequest is the input to a full conversion (priced + posted).
type ConvertRequest struct {
	UserID              uuid.UUID
	FromAccountPublicID uuid.UUID
	ToAccountPublicID   uuid.UUID
	Amount              int64 // minor units of the source wallet's currency
	IdempotencyKey      string
}

// Usecase is the business-logic port for FX quotes and conversions.
type Usecase interface {
	Quote(ctx context.Context, from, to string, amount int64) (Quote, error)
	Convert(ctx context.Context, req ConvertRequest) (Quote, error)
}
