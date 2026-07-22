// Package domainerr holds the common domain sentinels shared across services.
// Living in pkg means the apperror mapper can classify them without importing
// any service's internal packages.
package domainerr

import "errors"

var (
	// ErrNotFound means a requested resource does not exist.
	ErrNotFound = errors.New("resource not found")
	// ErrInvalidCurrency means a currency code is not in the money registry.
	ErrInvalidCurrency = errors.New("invalid currency")
	// ErrInvalidEmail means an email address failed format validation.
	ErrInvalidEmail = errors.New("invalid email")
	// ErrUnbalancedEntry means a journal entry does not sum to zero.
	ErrUnbalancedEntry = errors.New("journal entry does not balance")
	// ErrCurrencyMismatch means an entry mixed currencies.
	ErrCurrencyMismatch = errors.New("currency mismatch")
	// ErrInsufficientFunds means a debit would overdraw an account.
	ErrInsufficientFunds = errors.New("insufficient funds")
	// ErrAccountNotActive means money movement hit a frozen/closed account.
	ErrAccountNotActive = errors.New("account is not active")
	// ErrConflict means an idempotency key was reused with a different body.
	ErrConflict = errors.New("conflict")
	// ErrForbidden means the caller is authenticated but not allowed to act on
	// the resource (e.g. a wallet they do not own).
	ErrForbidden = errors.New("forbidden")
)
