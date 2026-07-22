package apperror_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/aziemp66/saldo-learning-hub/pkg/apperror"
	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
)

func TestHTTPStatus(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantHTTP int
		wantCode string
	}{
		{"nil", nil, http.StatusOK, "ok"},
		{"not found", domainerr.ErrNotFound, http.StatusNotFound, "not_found"},
		{"forbidden", domainerr.ErrForbidden, http.StatusForbidden, "forbidden"},
		{"conflict", domainerr.ErrConflict, http.StatusConflict, "conflict"},
		{"insufficient funds", domainerr.ErrInsufficientFunds, http.StatusUnprocessableEntity, "unprocessable"},
		{"account not active", domainerr.ErrAccountNotActive, http.StatusUnprocessableEntity, "unprocessable"},
		{"invalid email", domainerr.ErrInvalidEmail, http.StatusBadRequest, "invalid_request"},
		{"invalid currency", domainerr.ErrInvalidCurrency, http.StatusBadRequest, "invalid_request"},
		{"unbalanced entry", domainerr.ErrUnbalancedEntry, http.StatusBadRequest, "invalid_request"},
		{"unknown", errors.New("boom"), http.StatusInternalServerError, "internal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotHTTP, gotCode, _ := apperror.HTTPStatus(tt.err)
			assert.Equal(t, tt.wantHTTP, gotHTTP)
			assert.Equal(t, tt.wantCode, gotCode)
		})
	}
}

func TestGRPCStatus(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want codes.Code
	}{
		{"nil", nil, codes.OK},
		{"not found", domainerr.ErrNotFound, codes.NotFound},
		{"forbidden", domainerr.ErrForbidden, codes.PermissionDenied},
		{"conflict", domainerr.ErrConflict, codes.AlreadyExists},
		{"insufficient funds", domainerr.ErrInsufficientFunds, codes.FailedPrecondition},
		{"invalid email", domainerr.ErrInvalidEmail, codes.InvalidArgument},
		{"unknown", errors.New("boom"), codes.Internal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := apperror.GRPCStatus(tt.err)
			assert.Equal(t, tt.want, status.Code(got))
		})
	}
}

func TestFromGRPC_RoundTrips(t *testing.T) {
	// A domain sentinel mapped to gRPC and back must land on a matching sentinel.
	tests := []struct {
		name string
		in   error
		want error
	}{
		{"not found", domainerr.ErrNotFound, domainerr.ErrNotFound},
		{"forbidden", domainerr.ErrForbidden, domainerr.ErrForbidden},
		{"conflict", domainerr.ErrConflict, domainerr.ErrConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wire := apperror.GRPCStatus(tt.in)
			assert.ErrorIs(t, apperror.FromGRPC(wire), tt.want)
		})
	}

	assert.NoError(t, apperror.FromGRPC(nil))

	// FailedPrecondition + InvalidArgument map back to representative sentinels.
	assert.ErrorIs(t, apperror.FromGRPC(apperror.GRPCStatus(domainerr.ErrAccountNotActive)), domainerr.ErrAccountNotActive)
	assert.ErrorIs(t, apperror.FromGRPC(apperror.GRPCStatus(domainerr.ErrInvalidCurrency)), domainerr.ErrInvalidCurrency)

	// A non-status error passes through unchanged.
	plain := errors.New("not a status")
	assert.Equal(t, plain, apperror.FromGRPC(plain))

	// An unmapped code (e.g. Unavailable) is returned verbatim, not swallowed.
	unavail := status.Error(codes.Unavailable, "down")
	assert.Equal(t, unavail, apperror.FromGRPC(unavail))
}
