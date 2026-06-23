// Package grpc is the Accounting delivery layer implementing AccountingServer.
// It maps public<->internal ids at the edge and domain errors to gRPC codes.
package grpc

import (
	"context"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	accountingv1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/accounting"
	"github.com/aziemp66/saldo-learning-hub/pkg/apperror"
	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/domain"
)

// Server adapts the Account and Ledger usecases to the gRPC contract.
type Server struct {
	accountingv1.UnimplementedAccountingServer
	accounts domain.AccountUsecase
	ledger   domain.LedgerUsecase
}

// NewServer builds the Accounting gRPC delivery server.
func NewServer(accounts domain.AccountUsecase, ledger domain.LedgerUsecase) *Server {
	return &Server{accounts: accounts, ledger: ledger}
}

func toProtoAccount(a domain.Account) *accountingv1.Account {
	return &accountingv1.Account{
		Id:        a.ID.String(),
		PublicId:  a.PublicID.String(),
		UserId:    a.UserID.String(),
		Currency:  a.Currency,
		Balance:   a.Balance,
		Status:    a.Status,
		CreatedAt: a.CreatedAt.Format(time.RFC3339),
	}
}

func toProtoEntry(e domain.JournalEntry) *accountingv1.JournalEntry {
	postings := make([]*accountingv1.Posting, 0, len(e.Postings))
	for _, p := range e.Postings {
		postings = append(postings, &accountingv1.Posting{
			Id: p.ID.String(), EntryId: p.EntryID.String(), AccountId: p.AccountID.String(),
			Amount: p.Amount, Currency: p.Currency, CreatedAt: p.CreatedAt.Format(time.RFC3339),
		})
	}
	return &accountingv1.JournalEntry{
		Id: e.ID.String(), PublicId: e.PublicID.String(), Reference: e.Reference,
		Postings: postings, CreatedAt: e.CreatedAt.Format(time.RFC3339),
	}
}

func (s *Server) CreateAccount(ctx context.Context, req *accountingv1.CreateAccountRequest) (*accountingv1.Account, error) {
	userPID, err := uuid.Parse(req.GetUserPublicId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_public_id")
	}
	acc, err := s.accounts.Create(ctx, userPID, req.GetCurrency())
	if err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	return toProtoAccount(acc), nil
}

func (s *Server) GetAccount(ctx context.Context, req *accountingv1.GetAccountRequest) (*accountingv1.Account, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid id")
	}
	acc, err := s.accounts.Get(ctx, id)
	if err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	return toProtoAccount(acc), nil
}

func (s *Server) GetAccountByPublicID(ctx context.Context, req *accountingv1.GetAccountByPublicIDRequest) (*accountingv1.Account, error) {
	pid, err := uuid.Parse(req.GetPublicId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid public_id")
	}
	acc, err := s.accounts.GetByPublicID(ctx, pid)
	if err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	return toProtoAccount(acc), nil
}

func (s *Server) ListAccounts(ctx context.Context, req *accountingv1.ListAccountsRequest) (*accountingv1.ListAccountsResponse, error) {
	accs, err := s.accounts.List(ctx, req.GetPage(), req.GetSize())
	if err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	return toListResponse(accs), nil
}

func (s *Server) ListAccountsByUser(ctx context.Context, req *accountingv1.ListAccountsByUserRequest) (*accountingv1.ListAccountsResponse, error) {
	userPID, err := uuid.Parse(req.GetUserPublicId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_public_id")
	}
	accs, err := s.accounts.ListByUserPublicID(ctx, userPID, req.GetPage(), req.GetSize())
	if err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	return toListResponse(accs), nil
}

func toListResponse(accs []domain.Account) *accountingv1.ListAccountsResponse {
	out := make([]*accountingv1.Account, 0, len(accs))
	for _, a := range accs {
		out = append(out, toProtoAccount(a))
	}
	return &accountingv1.ListAccountsResponse{Accounts: out}
}

func (s *Server) DeleteAccount(ctx context.Context, req *accountingv1.DeleteAccountRequest) (*accountingv1.DeleteAccountResponse, error) {
	pid, err := uuid.Parse(req.GetPublicId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid public_id")
	}
	if err := s.accounts.DeleteByPublicID(ctx, pid); err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	return &accountingv1.DeleteAccountResponse{}, nil
}

func (s *Server) GetBalance(ctx context.Context, req *accountingv1.GetBalanceRequest) (*accountingv1.BalanceResponse, error) {
	pid, err := uuid.Parse(req.GetPublicId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid public_id")
	}
	bal, err := s.accounts.BalanceByPublicID(ctx, pid)
	if err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	return &accountingv1.BalanceResponse{Balance: bal}, nil
}

// PostEntry resolves each posting's account public id to its internal id and the
// account's currency (rejecting a currency mismatch), then posts the entry.
func (s *Server) PostEntry(ctx context.Context, req *accountingv1.PostEntryRequest) (*accountingv1.JournalEntry, error) {
	postings := make([]domain.PostingInput, 0, len(req.GetPostings()))
	for _, p := range req.GetPostings() {
		accPID, err := uuid.Parse(p.GetAccountId())
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid posting account_id")
		}
		acc, err := s.accounts.GetByPublicID(ctx, accPID)
		if err != nil {
			return nil, apperror.GRPCStatus(err)
		}
		if p.GetCurrency() != "" && p.GetCurrency() != acc.Currency {
			return nil, apperror.GRPCStatus(domainerr.ErrCurrencyMismatch)
		}
		postings = append(postings, domain.PostingInput{AccountID: acc.ID, Amount: p.GetAmount(), Currency: acc.Currency})
	}
	entry, err := s.ledger.PostEntry(ctx, req.GetReference(), req.GetIdempotencyKey(), postings)
	if err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	return toProtoEntry(entry), nil
}

func (s *Server) GetEntry(ctx context.Context, req *accountingv1.GetEntryRequest) (*accountingv1.JournalEntry, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid id")
	}
	entry, err := s.ledger.GetEntry(ctx, id)
	if err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	return toProtoEntry(entry), nil
}

func (s *Server) GetEntryByPublicID(ctx context.Context, req *accountingv1.GetEntryByPublicIDRequest) (*accountingv1.JournalEntry, error) {
	pid, err := uuid.Parse(req.GetPublicId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid public_id")
	}
	entry, err := s.ledger.GetEntryByPublicID(ctx, pid)
	if err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	return toProtoEntry(entry), nil
}

func (s *Server) ListAccountPostings(ctx context.Context, req *accountingv1.ListAccountPostingsRequest) (*accountingv1.ListPostingsResponse, error) {
	accPID, err := uuid.Parse(req.GetAccountPublicId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid account_public_id")
	}
	acc, err := s.accounts.GetByPublicID(ctx, accPID)
	if err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	postings, err := s.ledger.Statement(ctx, acc.ID, req.GetPage(), req.GetSize())
	if err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	out := make([]*accountingv1.Posting, 0, len(postings))
	for _, p := range postings {
		out = append(out, &accountingv1.Posting{
			Id: p.ID.String(), EntryId: p.EntryID.String(), AccountId: p.AccountID.String(),
			Amount: p.Amount, Currency: p.Currency, CreatedAt: p.CreatedAt.Format(time.RFC3339),
		})
	}
	return &accountingv1.ListPostingsResponse{Postings: out}, nil
}

// PostConversion commits the two balanced single-currency entries for an FX
// conversion. The account ids are internal v7 ids resolved by the Exchange
// service before delegation.
func (s *Server) PostConversion(ctx context.Context, req *accountingv1.PostConversionRequest) (*accountingv1.PostConversionResponse, error) {
	fromID, err := uuid.Parse(req.GetFromAccountId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid from_account_id")
	}
	toID, err := uuid.Parse(req.GetToAccountId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid to_account_id")
	}
	res, err := s.ledger.PostConversion(ctx, domain.ConversionRequest{
		Reference: req.GetReference(), IdempotencyKey: req.GetIdempotencyKey(),
		FromAccountID: fromID, ToAccountID: toID,
		GrossIn: req.GetGrossIn(), NetOut: req.GetNetOut(), FeeOut: req.GetFeeOut(),
	})
	if err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	return &accountingv1.PostConversionResponse{
		OutEntryId: res.OutEntryPublicID.String(),
		InEntryId:  res.InEntryPublicID.String(),
	}, nil
}
