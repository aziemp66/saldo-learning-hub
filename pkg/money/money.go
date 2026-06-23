// Package money is the shared money value object: exact amounts in int64 minor
// units plus a currency validated against a per-currency exponent registry.
package money

import (
	"errors"
	"fmt"
)

var (
	// ErrInvalidCurrency means the code is not in the registry.
	ErrInvalidCurrency = errors.New("invalid currency")
	// ErrCurrencyMismatch means arithmetic mixed two currencies.
	ErrCurrencyMismatch = errors.New("currency mismatch")
)

// Currency is an ISO-4217 code with a FIXED minor-unit exponent.
type Currency struct {
	Code     string
	Exponent int32 // decimal places: USD/EUR=2, IDR=0 (JPY=0, BHD=3, ...)
}

// registry is the single source of truth for supported currencies. Add a row
// to support a new currency -- nothing else hardcodes a currency list.
var registry = map[string]Currency{
	"USD": {Code: "USD", Exponent: 2},
	"EUR": {Code: "EUR", Exponent: 2},
	"IDR": {Code: "IDR", Exponent: 0},
}

// Lookup returns the registered currency, and whether it exists.
func Lookup(code string) (Currency, bool) { c, ok := registry[code]; return c, ok }

// IsValid reports whether code is a registered currency.
func IsValid(code string) bool { _, ok := registry[code]; return ok }

// Money is an exact amount in minor units plus a registered currency.
// NEVER use float64 for money.
type Money struct {
	Amount   int64 // minor units; with exponent 2, 1050 == 10.50
	Currency string
}

// New validates the currency against the registry before constructing.
func New(amount int64, currency string) (Money, error) {
	if !IsValid(currency) {
		return Money{}, ErrInvalidCurrency
	}
	return Money{Amount: amount, Currency: currency}, nil
}

// MustNew is New for already-trusted input (tests, constants).
func MustNew(amount int64, currency string) Money {
	m, err := New(amount, currency)
	if err != nil {
		panic(err)
	}
	return m
}

func (m Money) IsZero() bool { return m.Amount == 0 }

// Negate returns -m (used to build the opposite posting).
func (m Money) Negate() Money { return Money{Amount: -m.Amount, Currency: m.Currency} }

// Add returns m+other, or ErrCurrencyMismatch when currencies differ.
func (m Money) Add(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, ErrCurrencyMismatch
	}
	return Money{Amount: m.Amount + other.Amount, Currency: m.Currency}, nil
}

// Sub returns m-other, or ErrCurrencyMismatch when currencies differ.
func (m Money) Sub(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, ErrCurrencyMismatch
	}
	return Money{Amount: m.Amount - other.Amount, Currency: m.Currency}, nil
}

// String renders using the currency's exponent:
//
//	1050 USD -> "10.50 USD";  1050 IDR -> "1050 IDR" (exponent 0).
func (m Money) String() string {
	cur, ok := Lookup(m.Currency)
	if !ok {
		return fmt.Sprintf("%d %s", m.Amount, m.Currency) // never silently lie
	}
	sign, a := "", m.Amount
	if a < 0 {
		sign, a = "-", -a
	}
	if cur.Exponent == 0 {
		return fmt.Sprintf("%s%d %s", sign, a, m.Currency)
	}
	div := int64(1)
	for i := int32(0); i < cur.Exponent; i++ {
		div *= 10
	}
	return fmt.Sprintf("%s%d.%0*d %s", sign, a/div, int(cur.Exponent), a%div, m.Currency)
}
