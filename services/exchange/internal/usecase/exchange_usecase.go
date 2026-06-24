// Package usecase holds the Exchange business logic: rate pricing (across
// per-currency exponents, with a ceil fee) and conversion orchestration that
// delegates the atomic ledger write to accounting over gRPC.
package usecase

import (
	"context"
	"errors"
	"math"

	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
	"github.com/aziemp66/saldo-learning-hub/pkg/money"
	"github.com/aziemp66/saldo-learning-hub/services/exchange/internal/domain"
)

// feeBps is the PRIVATE conversion fee in basis points (1 bps = 0.01%). It never
// crosses the service boundary: callers see only the priced net/fee amounts.
const feeBps = 150 // 1.5%

type exchangeUsecase struct {
	rates domain.RateRepository
	post  domain.ConversionPoster
}

// NewExchangeUsecase wires the rate store and the accounting conversion port.
func NewExchangeUsecase(rates domain.RateRepository, post domain.ConversionPoster) domain.ExchangeUsecase {
	return &exchangeUsecase{rates: rates, post: post}
}

// Quote prices a conversion of `amount` minor units of `from` into `to`. It
// converts across the two currencies' exponents and applies the fee with a CEIL
// rounding (the house never loses a sub-unit). It fails CLOSED: any missing
// rate or invalid currency yields an error rather than a zero quote.
func (u *exchangeUsecase) Quote(ctx context.Context, from, to string, amount int64) (domain.Quote, error) {
	return u.quote(ctx, from, to, amount)
}

func (u *exchangeUsecase) quote(ctx context.Context, from, to string, amount int64) (domain.Quote, error) {
	if from == to {
		return domain.Quote{}, domain.ErrSameCurrency
	}
	fromCur, ok := money.Lookup(from)
	if !ok {
		return domain.Quote{}, domainerr.ErrInvalidCurrency
	}
	toCur, ok := money.Lookup(to)
	if !ok {
		return domain.Quote{}, domainerr.ErrInvalidCurrency
	}
	if amount <= 0 {
		return domain.Quote{}, domainerr.ErrInvalidCurrency
	}

	rate, err := u.rates.GetLatest(ctx, from, to)
	if err != nil {
		if errors.Is(err, domainerr.ErrNotFound) {
			return domain.Quote{}, domain.ErrRateUnavailable
		}
		return domain.Quote{}, err
	}
	if rate.Rate <= 0 {
		return domain.Quote{}, domain.ErrRateUnavailable // fail closed on a bad rate
	}

	// minorTo = amount * rate * 10^(toExp - fromExp).
	// Compute in float, then round to nearest minor unit of the destination.
	scale := math.Pow(10, float64(toCur.Exponent-fromCur.Exponent))
	grossOutF := float64(amount) * rate.Rate * scale
	grossOut := int64(math.Round(grossOutF))
	if grossOut <= 0 {
		return domain.Quote{}, domain.ErrRateUnavailable // dust amount; refuse
	}

	// Fee on the gross destination amount, CEIL so the house keeps the remainder.
	feeOut := int64(math.Ceil(float64(grossOut) * feeBps / 10000.0))
	netOut := grossOut - feeOut
	if netOut <= 0 {
		return domain.Quote{}, domain.ErrRateUnavailable // fee would consume the whole amount
	}

	return domain.Quote{
		From:    from,
		To:      to,
		GrossIn: amount,
		NetOut:  netOut,
		FeeOut:  feeOut,
		Rate:    rate.Rate,
	}, nil
}

// Convert verifies both wallets belong to the user, prices the conversion from
// the source wallet's currency to the destination's, and delegates the atomic
// two-entry write to accounting.PostConversion.
func (u *exchangeUsecase) Convert(ctx context.Context, req domain.ConvertRequest) (domain.Quote, error) {
	fromWallet, err := u.post.GetWallet(ctx, req.FromAccountPublicID)
	if err != nil {
		return domain.Quote{}, err
	}
	toWallet, err := u.post.GetWallet(ctx, req.ToAccountPublicID)
	if err != nil {
		return domain.Quote{}, err
	}

	// Ownership: both wallets must belong to the requesting user.
	if fromWallet.UserID != req.UserID || toWallet.UserID != req.UserID {
		return domain.Quote{}, domain.ErrNotOwner
	}
	if fromWallet.Currency == toWallet.Currency {
		return domain.Quote{}, domain.ErrSameCurrency
	}

	q, err := u.quote(ctx, fromWallet.Currency, toWallet.Currency, req.Amount)
	if err != nil {
		return domain.Quote{}, err
	}

	res, err := u.post.PostConversion(ctx, domain.PostConversionInput{
		Reference:      "fx:" + fromWallet.Currency + "->" + toWallet.Currency,
		IdempotencyKey: req.IdempotencyKey,
		FromAccountID:  fromWallet.InternalID,
		ToAccountID:    toWallet.InternalID,
		GrossIn:        q.GrossIn,
		NetOut:         q.NetOut,
		FeeOut:         q.FeeOut,
	})
	if err != nil {
		return domain.Quote{}, err
	}
	_ = res // entry public ids available if the response contract later needs them
	return q, nil
}
