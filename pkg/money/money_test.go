package money_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/aziemp66/saldo-learning-hub/pkg/money"
)

func TestMoney_String_PerCurrencyExponent(t *testing.T) {
	tests := []struct {
		name   string
		amount int64
		cur    string
		want   string
	}{
		{"usd whole", 1000, "USD", "10.00 USD"},
		{"usd cents", 1050, "USD", "10.50 USD"},
		{"eur negative", -1050, "EUR", "-10.50 EUR"},
		{"idr zero-decimal", 1050, "IDR", "1050 IDR"}, // exponent 0 -> NOT "10.50"
		{"idr small", 5, "IDR", "5 IDR"},
		{"zero", 0, "USD", "0.00 USD"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, money.MustNew(tt.amount, tt.cur).String())
		})
	}
}

func TestMoney_New_RejectsUnknownCurrency(t *testing.T) {
	_, err := money.New(100, "XXX")
	assert.ErrorIs(t, err, money.ErrInvalidCurrency)
}

func TestMoney_Add_CurrencyMismatch(t *testing.T) {
	usd := money.MustNew(100, "USD")
	idr := money.MustNew(100, "IDR")
	_, err := usd.Add(idr)
	assert.ErrorIs(t, err, money.ErrCurrencyMismatch)
}

func TestMoney_AddSub_SameCurrency(t *testing.T) {
	a := money.MustNew(1000, "USD")
	b := money.MustNew(250, "USD")
	sum, err := a.Add(b)
	assert.NoError(t, err)
	assert.Equal(t, int64(1250), sum.Amount)
	diff, err := a.Sub(b)
	assert.NoError(t, err)
	assert.Equal(t, int64(750), diff.Amount)
}

func TestMoney_Negate_Zero(t *testing.T) {
	assert.Equal(t, int64(-5), money.MustNew(5, "IDR").Negate().Amount)
	assert.True(t, money.MustNew(0, "USD").IsZero())
}
