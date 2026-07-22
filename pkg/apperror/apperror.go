// Package apperror is the single edge mapper turning any error into a stable
// (status, code, message) tuple for both HTTP (gateway) and gRPC (services).
package apperror

import (
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/aziemp66/saldo-learning-hub/pkg/domainerr"
)

// HTTPStatus maps any error to (status, stableCode, safeMessage). Used by the
// gateway BFF to translate gRPC/domain errors into a stable REST contract.
func HTTPStatus(err error) (httpStatus int, code, message string) {
	switch {
	case err == nil:
		return http.StatusOK, "ok", ""
	case errors.Is(err, domainerr.ErrNotFound):
		return http.StatusNotFound, "not_found", err.Error()
	case errors.Is(err, domainerr.ErrForbidden):
		return http.StatusForbidden, "forbidden", err.Error()
	case errors.Is(err, domainerr.ErrConflict):
		return http.StatusConflict, "conflict", err.Error()
	case errors.Is(err, domainerr.ErrInsufficientFunds),
		errors.Is(err, domainerr.ErrAccountNotActive):
		return http.StatusUnprocessableEntity, "unprocessable", err.Error()
	case errors.Is(err, domainerr.ErrInvalidCurrency),
		errors.Is(err, domainerr.ErrInvalidEmail),
		errors.Is(err, domainerr.ErrCurrencyMismatch),
		errors.Is(err, domainerr.ErrUnbalancedEntry):
		return http.StatusBadRequest, "invalid_request", err.Error()
	}

	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		return http.StatusUnprocessableEntity, "validation_failed", ve.Error()
	}

	return http.StatusInternalServerError, "internal", "internal error"
}

// GRPCStatus maps any error to a gRPC status. Used by service delivery layers so
// the wire carries a typed code the gateway can map back to HTTP.
func GRPCStatus(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, domainerr.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domainerr.ErrForbidden):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, domainerr.ErrConflict):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, domainerr.ErrInsufficientFunds),
		errors.Is(err, domainerr.ErrAccountNotActive):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, domainerr.ErrInvalidCurrency),
		errors.Is(err, domainerr.ErrInvalidEmail),
		errors.Is(err, domainerr.ErrCurrencyMismatch),
		errors.Is(err, domainerr.ErrUnbalancedEntry):
		return status.Error(codes.InvalidArgument, err.Error())
	}

	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		return status.Error(codes.InvalidArgument, ve.Error())
	}

	return status.Error(codes.Internal, "internal error")
}

// FromGRPC turns a gRPC status error back into a domain sentinel so the gateway
// can run it through HTTPStatus and produce a consistent REST response.
func FromGRPC(err error) error {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok {
		return err
	}
	switch st.Code() {
	case codes.NotFound:
		return domainerr.ErrNotFound
	case codes.PermissionDenied:
		return domainerr.ErrForbidden
	case codes.AlreadyExists:
		return domainerr.ErrConflict
	case codes.FailedPrecondition:
		// Best-effort: surface as unprocessable; the message carries detail.
		return domainerr.ErrAccountNotActive
	case codes.InvalidArgument:
		return domainerr.ErrInvalidCurrency
	default:
		return err
	}
}
