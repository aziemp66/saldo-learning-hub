// Package grpc is the Exchange delivery layer implementing ExchangeServer. It
// maps the wire contract to the usecase and domain errors to gRPC codes.
package grpc

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	exchangev1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/exchange"
	"github.com/aziemp66/saldo-learning-hub/pkg/apperror"
	"github.com/aziemp66/saldo-learning-hub/services/exchange/internal/domain"
)

// Server adapts the Exchange usecase to the gRPC contract.
type Server struct {
	exchangev1.UnimplementedExchangeServer
	uc domain.ExchangeUsecase
}

// NewServer builds the Exchange gRPC delivery server.
func NewServer(uc domain.ExchangeUsecase) *Server {
	return &Server{uc: uc}
}

func toProtoQuote(q domain.Quote) *exchangev1.QuoteResponse {
	return &exchangev1.QuoteResponse{
		From:    q.From,
		To:      q.To,
		GrossIn: q.GrossIn,
		NetOut:  q.NetOut,
		FeeOut:  q.FeeOut,
		Rate:    q.Rate,
	}
}

// mapErr translates Exchange-specific sentinels first, then falls back to the
// shared apperror gRPC mapping.
func mapErr(err error) error {
	switch {
	case errors.Is(err, domain.ErrRateUnavailable):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, domain.ErrSameCurrency):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, domain.ErrNotOwner):
		return status.Error(codes.PermissionDenied, err.Error())
	}
	return apperror.GRPCStatus(err)
}

func (s *Server) Quote(ctx context.Context, req *exchangev1.QuoteRequest) (*exchangev1.QuoteResponse, error) {
	q, err := s.uc.Quote(ctx, req.GetFrom(), req.GetTo(), req.GetAmount())
	if err != nil {
		return nil, mapErr(err)
	}
	return toProtoQuote(q), nil
}

func (s *Server) Convert(ctx context.Context, req *exchangev1.ConvertRequest) (*exchangev1.QuoteResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	fromPID, err := uuid.Parse(req.GetFromAccountPublicId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid from_account_public_id")
	}
	toPID, err := uuid.Parse(req.GetToAccountPublicId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid to_account_public_id")
	}
	q, err := s.uc.Convert(ctx, domain.ConvertRequest{
		UserID:              userID,
		FromAccountPublicID: fromPID,
		ToAccountPublicID:   toPID,
		Amount:              req.GetAmount(),
		IdempotencyKey:      req.GetIdempotencyKey(),
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return toProtoQuote(q), nil
}
