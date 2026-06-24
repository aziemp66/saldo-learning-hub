// Package adapter contains the outbound adapter implementing the Exchange domain
// ports over the accounting gRPC client: wallet verification and the delegated
// atomic two-entry conversion write.
package adapter

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	accountingv1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/accounting"
	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
	"github.com/aziemp66/saldo-learning-hub/services/exchange/internal/domain"
)

// accountingPoster implements domain.ConversionPoster over the accounting client.
type accountingPoster struct{ client accountingv1.AccountingClient }

// NewAccountingPoster adapts the accounting gRPC client to the ConversionPoster port.
func NewAccountingPoster(client accountingv1.AccountingClient) domain.ConversionPoster {
	return &accountingPoster{client: client}
}

// GetWallet resolves a wallet by public id, returning its internal id, owner and
// currency so the Exchange can verify ownership before delegating the posting.
func (a *accountingPoster) GetWallet(ctx context.Context, accountPublicID uuid.UUID) (domain.WalletInfo, error) {
	acc, err := a.client.GetAccountByPublicID(ctx, &accountingv1.GetAccountByPublicIDRequest{
		PublicId: accountPublicID.String(),
	})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return domain.WalletInfo{}, domainerr.ErrNotFound
		}
		return domain.WalletInfo{}, err
	}
	internalID, err := uuid.Parse(acc.GetId())
	if err != nil {
		return domain.WalletInfo{}, errors.New("accounting returned an invalid account id")
	}
	userID, err := uuid.Parse(acc.GetUserId())
	if err != nil {
		return domain.WalletInfo{}, errors.New("accounting returned an invalid user id")
	}
	return domain.WalletInfo{
		InternalID: internalID,
		UserID:     userID,
		Currency:   acc.GetCurrency(),
		Status:     acc.GetStatus(),
	}, nil
}

// PostConversion delegates the atomic two-entry write to accounting.
func (a *accountingPoster) PostConversion(ctx context.Context, in domain.PostConversionInput) (domain.PostConversionResult, error) {
	resp, err := a.client.PostConversion(ctx, &accountingv1.PostConversionRequest{
		Reference:      in.Reference,
		IdempotencyKey: in.IdempotencyKey,
		FromAccountId:  in.FromAccountID.String(),
		ToAccountId:    in.ToAccountID.String(),
		GrossIn:        in.GrossIn,
		NetOut:         in.NetOut,
		FeeOut:         in.FeeOut,
	})
	if err != nil {
		return domain.PostConversionResult{}, err
	}
	return domain.PostConversionResult{
		OutEntryPublicID: resp.GetOutEntryId(),
		InEntryPublicID:  resp.GetInEntryId(),
	}, nil
}
