package grpc_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	accountingv1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/accounting"
	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/delivery/grpc"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/domain"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/mocks"
)

func newServer(t *testing.T) (*grpc.Server, *mocks.MockAccountUsecase, *mocks.MockLedgerUsecase) {
	t.Helper()
	ctrl := gomock.NewController(t)
	accounts := mocks.NewMockAccountUsecase(ctrl)
	ledger := mocks.NewMockLedgerUsecase(ctrl)
	return grpc.NewServer(accounts, ledger), accounts, ledger
}

func TestServer_CreateAccount(t *testing.T) {
	ctx := context.Background()
	userPubID := uuid.New()

	t.Run("ok returns account", func(t *testing.T) {
		srv, accounts, _ := newServer(t)
		acc := domain.Account{
			ID:       uuid.New(),
			PublicID: uuid.New(),
			UserID:   uuid.New(),
			Currency: "USD",
			Status:   "active",
		}
		accounts.EXPECT().Create(ctx, userPubID, "USD").Return(acc, nil)

		resp, err := srv.CreateAccount(ctx, &accountingv1.CreateAccountRequest{
			UserPublicId: userPubID.String(),
			Currency:     "USD",
		})
		require.NoError(t, err)
		assert.Equal(t, acc.PublicID.String(), resp.PublicId)
		assert.Equal(t, "USD", resp.Currency)
	})

	t.Run("invalid user_public_id → InvalidArgument", func(t *testing.T) {
		srv, _, _ := newServer(t)
		_, err := srv.CreateAccount(ctx, &accountingv1.CreateAccountRequest{
			UserPublicId: "not-a-uuid",
			Currency:     "USD",
		})
		require.Error(t, err)
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("user not found → FailedPrecondition", func(t *testing.T) {
		srv, accounts, _ := newServer(t)
		accounts.EXPECT().Create(ctx, userPubID, "USD").Return(domain.Account{}, domainerr.ErrNotFound)

		_, err := srv.CreateAccount(ctx, &accountingv1.CreateAccountRequest{
			UserPublicId: userPubID.String(),
			Currency:     "USD",
		})
		require.Error(t, err)
		assert.Equal(t, codes.NotFound, status.Code(err))
	})

	t.Run("invalid currency → InvalidArgument from usecase", func(t *testing.T) {
		srv, accounts, _ := newServer(t)
		accounts.EXPECT().Create(ctx, userPubID, "XXX").Return(domain.Account{}, domainerr.ErrInvalidCurrency)

		_, err := srv.CreateAccount(ctx, &accountingv1.CreateAccountRequest{
			UserPublicId: userPubID.String(),
			Currency:     "XXX",
		})
		require.Error(t, err)
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})
}

func TestServer_GetAccountByPublicID(t *testing.T) {
	ctx := context.Background()
	pubID := uuid.New()

	t.Run("ok", func(t *testing.T) {
		srv, accounts, _ := newServer(t)
		acc := domain.Account{ID: uuid.New(), PublicID: pubID, Currency: "EUR", Status: "active"}
		accounts.EXPECT().GetByPublicID(ctx, pubID).Return(acc, nil)

		resp, err := srv.GetAccountByPublicID(ctx, &accountingv1.GetAccountByPublicIDRequest{PublicId: pubID.String()})
		require.NoError(t, err)
		assert.Equal(t, "EUR", resp.Currency)
	})

	t.Run("not found → NotFound", func(t *testing.T) {
		srv, accounts, _ := newServer(t)
		accounts.EXPECT().GetByPublicID(ctx, pubID).Return(domain.Account{}, domainerr.ErrNotFound)

		_, err := srv.GetAccountByPublicID(ctx, &accountingv1.GetAccountByPublicIDRequest{PublicId: pubID.String()})
		require.Error(t, err)
		assert.Equal(t, codes.NotFound, status.Code(err))
	})
}

func TestServer_GetBalance(t *testing.T) {
	ctx := context.Background()
	pubID := uuid.New()

	t.Run("ok", func(t *testing.T) {
		srv, accounts, _ := newServer(t)
		accounts.EXPECT().BalanceByPublicID(ctx, pubID).Return(int64(9900), nil)

		resp, err := srv.GetBalance(ctx, &accountingv1.GetBalanceRequest{PublicId: pubID.String()})
		require.NoError(t, err)
		assert.Equal(t, int64(9900), resp.Balance)
	})

	t.Run("invalid public_id → InvalidArgument", func(t *testing.T) {
		srv, _, _ := newServer(t)
		_, err := srv.GetBalance(ctx, &accountingv1.GetBalanceRequest{PublicId: "bad"})
		require.Error(t, err)
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})
}

func TestServer_PostEntry(t *testing.T) {
	ctx := context.Background()
	accPubID := uuid.New()
	accIntID := uuid.New()

	t.Run("ok balanced entry", func(t *testing.T) {
		srv, accounts, ledger := newServer(t)

		acc := domain.Account{ID: accIntID, PublicID: accPubID, Currency: "USD", Status: "active"}
		acc2PubID := uuid.New()
		acc2IntID := uuid.New()
		acc2 := domain.Account{ID: acc2IntID, PublicID: acc2PubID, Currency: "USD", Status: "active"}

		accounts.EXPECT().GetByPublicID(ctx, accPubID).Return(acc, nil)
		accounts.EXPECT().GetByPublicID(ctx, acc2PubID).Return(acc2, nil)

		entry := domain.JournalEntry{
			ID:       uuid.New(),
			PublicID: uuid.New(),
			Currency: "USD",
			Postings: []domain.Posting{
				{ID: uuid.New(), EntryID: uuid.New(), AccountID: accIntID, Amount: -100, Currency: "USD"},
				{ID: uuid.New(), EntryID: uuid.New(), AccountID: acc2IntID, Amount: 100, Currency: "USD"},
			},
		}
		ledger.EXPECT().PostEntry(ctx, "ref", "", gomock.Any()).Return(entry, nil)

		resp, err := srv.PostEntry(ctx, &accountingv1.PostEntryRequest{
			Reference: "ref",
			Postings: []*accountingv1.PostingInput{
				{AccountId: accPubID.String(), Amount: -100},
				{AccountId: acc2PubID.String(), Amount: 100},
			},
		})
		require.NoError(t, err)
		assert.Len(t, resp.Postings, 2)
	})

	t.Run("currency mismatch → InvalidArgument", func(t *testing.T) {
		srv, accounts, _ := newServer(t)

		acc := domain.Account{ID: accIntID, PublicID: accPubID, Currency: "USD", Status: "active"}
		accounts.EXPECT().GetByPublicID(ctx, accPubID).Return(acc, nil)

		_, err := srv.PostEntry(ctx, &accountingv1.PostEntryRequest{
			Reference: "ref",
			Postings: []*accountingv1.PostingInput{
				{AccountId: accPubID.String(), Amount: -100, Currency: "EUR"}, // mismatch with account's USD
			},
		})
		require.Error(t, err)
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})
}

func TestServer_GetAccount(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()

	t.Run("ok", func(t *testing.T) {
		srv, accounts, _ := newServer(t)
		accounts.EXPECT().Get(ctx, id).Return(domain.Account{ID: id, Currency: "USD", Status: "active"}, nil)
		resp, err := srv.GetAccount(ctx, &accountingv1.GetAccountRequest{Id: id.String()})
		require.NoError(t, err)
		assert.Equal(t, "USD", resp.Currency)
	})

	t.Run("invalid id → InvalidArgument", func(t *testing.T) {
		srv, _, _ := newServer(t)
		_, err := srv.GetAccount(ctx, &accountingv1.GetAccountRequest{Id: "bad"})
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("not found → NotFound", func(t *testing.T) {
		srv, accounts, _ := newServer(t)
		accounts.EXPECT().Get(ctx, id).Return(domain.Account{}, domainerr.ErrNotFound)
		_, err := srv.GetAccount(ctx, &accountingv1.GetAccountRequest{Id: id.String()})
		assert.Equal(t, codes.NotFound, status.Code(err))
	})
}

func TestServer_ListAccounts(t *testing.T) {
	ctx := context.Background()

	t.Run("ok", func(t *testing.T) {
		srv, accounts, _ := newServer(t)
		accounts.EXPECT().List(ctx, int32(1), int32(20)).Return([]domain.Account{
			{ID: uuid.New(), Currency: "USD"}, {ID: uuid.New(), Currency: "EUR"},
		}, nil)
		resp, err := srv.ListAccounts(ctx, &accountingv1.ListAccountsRequest{Page: 1, Size: 20})
		require.NoError(t, err)
		assert.Len(t, resp.Accounts, 2)
	})

	t.Run("usecase error → Internal", func(t *testing.T) {
		srv, accounts, _ := newServer(t)
		accounts.EXPECT().List(ctx, int32(1), int32(20)).Return(nil, errors.New("boom"))
		_, err := srv.ListAccounts(ctx, &accountingv1.ListAccountsRequest{Page: 1, Size: 20})
		assert.Equal(t, codes.Internal, status.Code(err))
	})
}

func TestServer_ListAccountsByUser(t *testing.T) {
	ctx := context.Background()
	userPID := uuid.New()

	t.Run("ok", func(t *testing.T) {
		srv, accounts, _ := newServer(t)
		accounts.EXPECT().ListByUserPublicID(ctx, userPID, int32(1), int32(20)).Return([]domain.Account{
			{ID: uuid.New(), Currency: "IDR"},
		}, nil)
		resp, err := srv.ListAccountsByUser(ctx, &accountingv1.ListAccountsByUserRequest{
			UserPublicId: userPID.String(), Page: 1, Size: 20,
		})
		require.NoError(t, err)
		assert.Len(t, resp.Accounts, 1)
	})

	t.Run("invalid user_public_id → InvalidArgument", func(t *testing.T) {
		srv, _, _ := newServer(t)
		_, err := srv.ListAccountsByUser(ctx, &accountingv1.ListAccountsByUserRequest{UserPublicId: "bad"})
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})
}

func TestServer_DeleteAccount(t *testing.T) {
	ctx := context.Background()
	pid := uuid.New()

	t.Run("ok", func(t *testing.T) {
		srv, accounts, _ := newServer(t)
		accounts.EXPECT().DeleteByPublicID(ctx, pid).Return(nil)
		_, err := srv.DeleteAccount(ctx, &accountingv1.DeleteAccountRequest{PublicId: pid.String()})
		require.NoError(t, err)
	})

	t.Run("invalid public_id → InvalidArgument", func(t *testing.T) {
		srv, _, _ := newServer(t)
		_, err := srv.DeleteAccount(ctx, &accountingv1.DeleteAccountRequest{PublicId: "bad"})
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("not found → NotFound", func(t *testing.T) {
		srv, accounts, _ := newServer(t)
		accounts.EXPECT().DeleteByPublicID(ctx, pid).Return(domainerr.ErrNotFound)
		_, err := srv.DeleteAccount(ctx, &accountingv1.DeleteAccountRequest{PublicId: pid.String()})
		assert.Equal(t, codes.NotFound, status.Code(err))
	})
}

func TestServer_GetEntry(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()

	t.Run("ok", func(t *testing.T) {
		srv, _, ledger := newServer(t)
		ledger.EXPECT().GetEntry(ctx, id).Return(domain.JournalEntry{ID: id, PublicID: uuid.New(), Reference: "r"}, nil)
		resp, err := srv.GetEntry(ctx, &accountingv1.GetEntryRequest{Id: id.String()})
		require.NoError(t, err)
		assert.Equal(t, "r", resp.Reference)
	})

	t.Run("invalid id → InvalidArgument", func(t *testing.T) {
		srv, _, _ := newServer(t)
		_, err := srv.GetEntry(ctx, &accountingv1.GetEntryRequest{Id: "bad"})
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("not found → NotFound", func(t *testing.T) {
		srv, _, ledger := newServer(t)
		ledger.EXPECT().GetEntry(ctx, id).Return(domain.JournalEntry{}, domainerr.ErrNotFound)
		_, err := srv.GetEntry(ctx, &accountingv1.GetEntryRequest{Id: id.String()})
		assert.Equal(t, codes.NotFound, status.Code(err))
	})
}

func TestServer_GetEntryByPublicID(t *testing.T) {
	ctx := context.Background()
	pid := uuid.New()

	t.Run("ok", func(t *testing.T) {
		srv, _, ledger := newServer(t)
		ledger.EXPECT().GetEntryByPublicID(ctx, pid).Return(domain.JournalEntry{ID: uuid.New(), PublicID: pid, Reference: "r"}, nil)
		resp, err := srv.GetEntryByPublicID(ctx, &accountingv1.GetEntryByPublicIDRequest{PublicId: pid.String()})
		require.NoError(t, err)
		assert.Equal(t, "r", resp.Reference)
	})

	t.Run("invalid public_id → InvalidArgument", func(t *testing.T) {
		srv, _, _ := newServer(t)
		_, err := srv.GetEntryByPublicID(ctx, &accountingv1.GetEntryByPublicIDRequest{PublicId: "bad"})
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})
}

func TestServer_ListAccountPostings(t *testing.T) {
	ctx := context.Background()
	accPID := uuid.New()
	accIntID := uuid.New()

	t.Run("ok resolves public id then lists", func(t *testing.T) {
		srv, accounts, ledger := newServer(t)
		accounts.EXPECT().GetByPublicID(ctx, accPID).Return(domain.Account{ID: accIntID, PublicID: accPID}, nil)
		ledger.EXPECT().Statement(ctx, accIntID, int32(1), int32(20)).Return([]domain.Posting{
			{ID: uuid.New(), AccountID: accIntID, Amount: 100, Currency: "USD"},
		}, nil)
		resp, err := srv.ListAccountPostings(ctx, &accountingv1.ListAccountPostingsRequest{
			AccountPublicId: accPID.String(), Page: 1, Size: 20,
		})
		require.NoError(t, err)
		assert.Len(t, resp.Postings, 1)
	})

	t.Run("invalid account_public_id → InvalidArgument", func(t *testing.T) {
		srv, _, _ := newServer(t)
		_, err := srv.ListAccountPostings(ctx, &accountingv1.ListAccountPostingsRequest{AccountPublicId: "bad"})
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("account not found → NotFound", func(t *testing.T) {
		srv, accounts, _ := newServer(t)
		accounts.EXPECT().GetByPublicID(ctx, accPID).Return(domain.Account{}, domainerr.ErrNotFound)
		_, err := srv.ListAccountPostings(ctx, &accountingv1.ListAccountPostingsRequest{AccountPublicId: accPID.String()})
		assert.Equal(t, codes.NotFound, status.Code(err))
	})
}

func TestServer_PostEntry_InvalidAccountID(t *testing.T) {
	ctx := context.Background()
	srv, _, _ := newServer(t)
	_, err := srv.PostEntry(ctx, &accountingv1.PostEntryRequest{
		Reference: "r",
		Postings:  []*accountingv1.PostingInput{{AccountId: "bad", Amount: 1}},
	})
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestServer_PostConversion(t *testing.T) {
	ctx := context.Background()
	fromID := uuid.New()
	toID := uuid.New()

	t.Run("ok", func(t *testing.T) {
		srv, _, ledger := newServer(t)
		outPubID := uuid.New()
		inPubID := uuid.New()

		ledger.EXPECT().PostConversion(ctx, domain.ConversionRequest{
			Reference:     "conv",
			FromAccountID: fromID,
			ToAccountID:   toID,
			GrossIn:       1000,
			NetOut:        14500000,
			FeeOut:        500000,
		}).Return(domain.ConversionResult{
			OutEntryPublicID: outPubID,
			InEntryPublicID:  inPubID,
		}, nil)

		resp, err := srv.PostConversion(ctx, &accountingv1.PostConversionRequest{
			Reference:     "conv",
			FromAccountId: fromID.String(),
			ToAccountId:   toID.String(),
			GrossIn:       1000,
			NetOut:        14500000,
			FeeOut:        500000,
		})
		require.NoError(t, err)
		assert.Equal(t, outPubID.String(), resp.OutEntryId)
		assert.Equal(t, inPubID.String(), resp.InEntryId)
	})

	t.Run("invalid from_account_id → InvalidArgument", func(t *testing.T) {
		srv, _, _ := newServer(t)
		_, err := srv.PostConversion(ctx, &accountingv1.PostConversionRequest{
			FromAccountId: "bad",
			ToAccountId:   toID.String(),
		})
		require.Error(t, err)
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("insufficient funds → FailedPrecondition", func(t *testing.T) {
		srv, _, ledger := newServer(t)
		ledger.EXPECT().PostConversion(ctx, gomock.Any()).Return(domain.ConversionResult{}, domainerr.ErrInsufficientFunds)

		_, err := srv.PostConversion(ctx, &accountingv1.PostConversionRequest{
			Reference:     "conv",
			FromAccountId: fromID.String(),
			ToAccountId:   toID.String(),
			GrossIn:       1000,
			NetOut:        14500000,
			FeeOut:        500000,
		})
		require.Error(t, err)
		assert.Equal(t, codes.FailedPrecondition, status.Code(err))
	})
}
