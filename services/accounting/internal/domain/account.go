// Package domain holds the Accounting bounded context (Account + Ledger merged)
// pure types and the consumer-defined ports it depends on.
package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Account is a balance-bearing wallet. Balance is derived from postings.
type Account struct {
	ID        uuid.UUID // internal v7
	PublicID  uuid.UUID // external v4 (the only id exposed in APIs)
	UserID    uuid.UUID // identity user internal v7
	Currency  string
	Balance   int64 // minor units; derived from postings
	Status    string
	CreatedAt time.Time
}

// IsActive reports whether the account may participate in money movement.
func (a Account) IsActive() bool { return a.Status == "active" }

// AccountRepository persists wallets. Methods take explicit fields.
type AccountRepository interface {
	Create(ctx context.Context, id, publicID, userID uuid.UUID, currency string) (Account, error)
	GetByID(ctx context.Context, id uuid.UUID) (Account, error)
	GetByPublicID(ctx context.Context, publicID uuid.UUID) (Account, error)
	List(ctx context.Context, limit, offset int32) ([]Account, error)
	ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int32) ([]Account, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Balance(ctx context.Context, id uuid.UUID) (int64, error)
}

// UserVerifier is the port to the Identity service: it verifies a user exists
// (by public id) and returns the internal user id to store on the account. This
// replaces the dropped cross-DB foreign key with a gRPC verification.
type UserVerifier interface {
	ResolveUser(ctx context.Context, userPublicID uuid.UUID) (internalUserID uuid.UUID, err error)
}

// SystemWallets resolves the reserved per-currency FX-suspense and fee-income
// wallets seeded in 0002_fx_systemwallets.
type SystemWallets interface {
	Suspense(currency string) (uuid.UUID, bool)
	FeeIncome(currency string) (uuid.UUID, bool)
}

// AccountUsecase is the business-logic port for wallet lifecycle.
type AccountUsecase interface {
	Create(ctx context.Context, userPublicID uuid.UUID, currency string) (Account, error)
	Get(ctx context.Context, id uuid.UUID) (Account, error)
	GetByPublicID(ctx context.Context, publicID uuid.UUID) (Account, error)
	List(ctx context.Context, page, size int32) ([]Account, error)
	ListByUserPublicID(ctx context.Context, userPublicID uuid.UUID, page, size int32) ([]Account, error)
	DeleteByPublicID(ctx context.Context, publicID uuid.UUID) error
	BalanceByPublicID(ctx context.Context, publicID uuid.UUID) (int64, error)
}
