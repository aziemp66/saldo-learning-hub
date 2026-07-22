package http_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	identityv1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/identity"
)

// These cases exercise the `if err != nil { writeError }` upstream-error branch
// of every handler that lacked one, plus the JSON-bind 400 branch of the write
// endpoints -- so a failing upstream maps to the right REST status at the edge.

func TestHandlers_UpstreamErrorsMap(t *testing.T) {
	internal := status.Error(codes.Internal, "boom")

	t.Run("CreateUser upstream error → 500", func(t *testing.T) {
		router, identity, _, _ := setup(t)
		identity.EXPECT().CreateUser(gomock.Any(), gomock.Any()).Return(nil, internal)
		rec := doJSON(router, http.MethodPost, "/api/v1/users", map[string]any{"email": "a@x.com", "full_name": "Azie"}, nil)
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("ListUsers upstream error → 500", func(t *testing.T) {
		router, identity, _, _ := setup(t)
		identity.EXPECT().ListUsers(gomock.Any(), gomock.Any()).Return(nil, internal)
		rec := doJSON(router, http.MethodGet, "/api/v1/users", nil, nil)
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("UpdateUser upstream update error → 500", func(t *testing.T) {
		router, identity, _, _ := setup(t)
		pubID := uuid.NewString()
		identity.EXPECT().GetUserByPublicID(gomock.Any(), gomock.Any()).Return(&identityv1.User{Id: uuid.NewString(), PublicId: pubID}, nil)
		identity.EXPECT().UpdateUser(gomock.Any(), gomock.Any()).Return(nil, internal)
		rec := doJSON(router, http.MethodPatch, "/api/v1/users/"+pubID, map[string]any{"full_name": "New"}, nil)
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("DeleteUser upstream delete error → 500", func(t *testing.T) {
		router, identity, _, _ := setup(t)
		pubID := uuid.NewString()
		identity.EXPECT().GetUserByPublicID(gomock.Any(), gomock.Any()).Return(&identityv1.User{Id: uuid.NewString(), PublicId: pubID}, nil)
		identity.EXPECT().DeleteUser(gomock.Any(), gomock.Any()).Return(nil, internal)
		rec := doJSON(router, http.MethodDelete, "/api/v1/users/"+pubID, nil, nil)
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("CreateAccount bind error → 400", func(t *testing.T) {
		router, _, _, _ := setup(t)
		rec := doJSON(router, http.MethodPost, "/api/v1/accounts", map[string]any{"currency": "IDR"}, nil)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("GetAccount upstream error → 404", func(t *testing.T) {
		router, _, accounting, _ := setup(t)
		accounting.EXPECT().GetAccountByPublicID(gomock.Any(), gomock.Any()).Return(nil, status.Error(codes.NotFound, "nope"))
		rec := doJSON(router, http.MethodGet, "/api/v1/accounts/"+uuid.NewString(), nil, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("GetBalance upstream error → 404", func(t *testing.T) {
		router, _, accounting, _ := setup(t)
		accounting.EXPECT().GetBalance(gomock.Any(), gomock.Any()).Return(nil, status.Error(codes.NotFound, "nope"))
		rec := doJSON(router, http.MethodGet, "/api/v1/accounts/"+uuid.NewString()+"/balance", nil, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("ListAccountsByUser upstream error → 500", func(t *testing.T) {
		router, _, accounting, _ := setup(t)
		accounting.EXPECT().ListAccountsByUser(gomock.Any(), gomock.Any()).Return(nil, internal)
		rec := doJSON(router, http.MethodGet, "/api/v1/accounts/by-user/"+uuid.NewString(), nil, nil)
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("DeleteAccount upstream error → 500", func(t *testing.T) {
		router, _, accounting, _ := setup(t)
		accounting.EXPECT().DeleteAccount(gomock.Any(), gomock.Any()).Return(nil, internal)
		rec := doJSON(router, http.MethodDelete, "/api/v1/accounts/"+uuid.NewString(), nil, nil)
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("GetEntry upstream error → 404", func(t *testing.T) {
		router, _, accounting, _ := setup(t)
		accounting.EXPECT().GetEntryByPublicID(gomock.Any(), gomock.Any()).Return(nil, status.Error(codes.NotFound, "nope"))
		rec := doJSON(router, http.MethodGet, "/api/v1/ledger/entries/"+uuid.NewString(), nil, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("Quote bind error → 400", func(t *testing.T) {
		router, _, _, _ := setup(t)
		rec := doJSON(router, http.MethodPost, "/api/v1/exchange/quote", map[string]any{"from": "USD"}, nil)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("Quote upstream error → 400", func(t *testing.T) {
		router, _, _, exchange := setup(t)
		exchange.EXPECT().Quote(gomock.Any(), gomock.Any()).Return(nil, status.Error(codes.InvalidArgument, "bad currency"))
		rec := doJSON(router, http.MethodPost, "/api/v1/exchange/quote", map[string]any{"from": "USD", "to": "IDR", "amount": 1000}, nil)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("Convert bind error → 400", func(t *testing.T) {
		router, _, _, _ := setup(t)
		rec := doJSON(router, http.MethodPost, "/api/v1/exchange", map[string]any{"amount": 1000}, nil)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("Convert user resolve error → 404", func(t *testing.T) {
		router, identity, _, _ := setup(t)
		identity.EXPECT().GetUserByPublicID(gomock.Any(), gomock.Any()).Return(nil, status.Error(codes.NotFound, "nope"))
		rec := doJSON(router, http.MethodPost, "/api/v1/exchange", map[string]any{
			"user_id": uuid.NewString(), "from_account_id": uuid.NewString(), "to_account_id": uuid.NewString(), "amount": 1000,
		}, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}
