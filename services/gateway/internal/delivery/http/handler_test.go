package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	accountingv1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/accounting"
	exchangev1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/exchange"
	identityv1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/identity"
	deliveryhttp "github.com/aziemp66/saldo-learning-hub/services/gateway/internal/delivery/http"
	"github.com/aziemp66/saldo-learning-hub/services/gateway/internal/mocks"
)

func setup(t *testing.T) (*gin.Engine, *mocks.MockIdentityClient, *mocks.MockAccountingClient, *mocks.MockExchangeClient) {
	t.Helper()
	ctrl := gomock.NewController(t)
	identity := mocks.NewMockIdentityClient(ctrl)
	accounting := mocks.NewMockAccountingClient(ctrl)
	exchange := mocks.NewMockExchangeClient(ctrl)
	h := deliveryhttp.NewHandler(identity, accounting, exchange)
	router := deliveryhttp.NewRouter(h, zap.NewNop())
	return router, identity, accounting, exchange
}

func doJSON(router *gin.Engine, method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestCreateUser(t *testing.T) {
	t.Run("ok returns 201 with public id", func(t *testing.T) {
		router, identity, _, _ := setup(t)
		pubID := uuid.NewString()
		identity.EXPECT().CreateUser(gomock.Any(), gomock.Any()).Return(&identityv1.User{
			Id: uuid.NewString(), PublicId: pubID, Email: "a@x.com", FullName: "Azie",
		}, nil)

		rec := doJSON(router, http.MethodPost, "/api/v1/users", map[string]any{
			"email": "a@x.com", "full_name": "Azie",
		}, nil)

		require.Equal(t, http.StatusCreated, rec.Code)
		var resp map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Equal(t, pubID, resp["id"])
		assert.NotContains(t, resp, "internal_id") // never leak the internal id
	})

	t.Run("invalid body returns 400", func(t *testing.T) {
		router, _, _, _ := setup(t)
		rec := doJSON(router, http.MethodPost, "/api/v1/users", map[string]any{
			"email": "not-an-email",
		}, nil)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestGetUser_NotFound(t *testing.T) {
	router, identity, _, _ := setup(t)
	identity.EXPECT().GetUserByPublicID(gomock.Any(), gomock.Any()).
		Return(nil, status.Error(codes.NotFound, "resource not found"))

	rec := doJSON(router, http.MethodGet, "/api/v1/users/"+uuid.NewString(), nil, nil)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestCreateAccount(t *testing.T) {
	t.Run("ok returns 201", func(t *testing.T) {
		router, _, accounting, _ := setup(t)
		accounting.EXPECT().CreateAccount(gomock.Any(), gomock.Any()).Return(&accountingv1.Account{
			PublicId: uuid.NewString(), Currency: "IDR", Status: "active",
		}, nil)

		rec := doJSON(router, http.MethodPost, "/api/v1/accounts", map[string]any{
			"user_id": uuid.NewString(), "currency": "IDR",
		}, nil)
		assert.Equal(t, http.StatusCreated, rec.Code)
	})

	t.Run("unknown user maps gRPC NotFound to 404", func(t *testing.T) {
		router, _, accounting, _ := setup(t)
		accounting.EXPECT().CreateAccount(gomock.Any(), gomock.Any()).
			Return(nil, status.Error(codes.NotFound, "resource not found"))

		rec := doJSON(router, http.MethodPost, "/api/v1/accounts", map[string]any{
			"user_id": uuid.NewString(), "currency": "IDR",
		}, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestPostEntry(t *testing.T) {
	t.Run("ok forwards idempotency key and returns 201", func(t *testing.T) {
		router, _, accounting, _ := setup(t)
		accAID := uuid.NewString()
		accBID := uuid.NewString()

		accounting.EXPECT().PostEntry(gomock.Any(), gomock.AssignableToTypeOf(&accountingv1.PostEntryRequest{})).
			DoAndReturn(func(_ context.Context, req *accountingv1.PostEntryRequest, _ ...grpc.CallOption) (*accountingv1.JournalEntry, error) {
				assert.Equal(t, "idem-key-1", req.GetIdempotencyKey())
				require.Len(t, req.GetPostings(), 2)
				return &accountingv1.JournalEntry{
					PublicId: uuid.NewString(), Reference: req.GetReference(),
					Postings: []*accountingv1.Posting{
						{AccountId: accAID, Amount: -100, Currency: "IDR"},
						{AccountId: accBID, Amount: 100, Currency: "IDR"},
					},
				}, nil
			})

		rec := doJSON(router, http.MethodPost, "/api/v1/ledger/entries", map[string]any{
			"reference": "transfer",
			"postings": []map[string]any{
				{"account_id": accAID, "amount": -100, "currency": "IDR"},
				{"account_id": accBID, "amount": 100, "currency": "IDR"},
			},
		}, map[string]string{"Idempotency-Key": "idem-key-1"})

		assert.Equal(t, http.StatusCreated, rec.Code)
	})

	t.Run("unbalanced entry maps gRPC InvalidArgument to 400", func(t *testing.T) {
		router, _, accounting, _ := setup(t)
		accounting.EXPECT().PostEntry(gomock.Any(), gomock.Any()).
			Return(nil, status.Error(codes.InvalidArgument, "journal entry does not balance"))

		rec := doJSON(router, http.MethodPost, "/api/v1/ledger/entries", map[string]any{
			"reference": "bad",
			"postings": []map[string]any{
				{"account_id": uuid.NewString(), "amount": -100, "currency": "IDR"},
				{"account_id": uuid.NewString(), "amount": 50, "currency": "IDR"},
			},
		}, nil)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("single posting fails binding with 400", func(t *testing.T) {
		router, _, _, _ := setup(t)
		rec := doJSON(router, http.MethodPost, "/api/v1/ledger/entries", map[string]any{
			"reference": "bad",
			"postings": []map[string]any{
				{"account_id": uuid.NewString(), "amount": -100, "currency": "IDR"},
			},
		}, nil)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestListUsers(t *testing.T) {
	router, identity, _, _ := setup(t)
	identity.EXPECT().ListUsers(gomock.Any(), gomock.Any()).Return(&identityv1.ListUsersResponse{
		Users: []*identityv1.User{
			{PublicId: uuid.NewString(), Email: "a@x.com"},
			{PublicId: uuid.NewString(), Email: "b@x.com"},
		},
	}, nil)

	rec := doJSON(router, http.MethodGet, "/api/v1/users?page=1&size=20", nil, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var resp map[string][]map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Len(t, resp["users"], 2)
}

func TestUpdateUser(t *testing.T) {
	t.Run("ok resolves public id then updates", func(t *testing.T) {
		router, identity, _, _ := setup(t)
		pubID := uuid.NewString()
		intID := uuid.NewString()
		identity.EXPECT().GetUserByPublicID(gomock.Any(), gomock.Any()).Return(&identityv1.User{Id: intID, PublicId: pubID}, nil)
		identity.EXPECT().UpdateUser(gomock.Any(), gomock.AssignableToTypeOf(&identityv1.UpdateUserRequest{})).
			DoAndReturn(func(_ context.Context, req *identityv1.UpdateUserRequest, _ ...grpc.CallOption) (*identityv1.User, error) {
				assert.Equal(t, intID, req.GetId())
				return &identityv1.User{Id: intID, PublicId: pubID, FullName: req.GetFullName()}, nil
			})

		rec := doJSON(router, http.MethodPatch, "/api/v1/users/"+pubID, map[string]any{"full_name": "New Name"}, nil)
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("invalid body → 400", func(t *testing.T) {
		router, _, _, _ := setup(t)
		rec := doJSON(router, http.MethodPatch, "/api/v1/users/"+uuid.NewString(), map[string]any{}, nil)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("user not found → 404", func(t *testing.T) {
		router, identity, _, _ := setup(t)
		identity.EXPECT().GetUserByPublicID(gomock.Any(), gomock.Any()).Return(nil, status.Error(codes.NotFound, "nope"))
		rec := doJSON(router, http.MethodPatch, "/api/v1/users/"+uuid.NewString(), map[string]any{"full_name": "X"}, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestDeleteUser(t *testing.T) {
	router, identity, _, _ := setup(t)
	pubID := uuid.NewString()
	intID := uuid.NewString()
	identity.EXPECT().GetUserByPublicID(gomock.Any(), gomock.Any()).Return(&identityv1.User{Id: intID, PublicId: pubID}, nil)
	identity.EXPECT().DeleteUser(gomock.Any(), gomock.Any()).Return(&identityv1.DeleteUserResponse{}, nil)

	rec := doJSON(router, http.MethodDelete, "/api/v1/users/"+pubID, nil, nil)
	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func TestGetAccountAndBalance(t *testing.T) {
	t.Run("GetAccount ok", func(t *testing.T) {
		router, _, accounting, _ := setup(t)
		pubID := uuid.NewString()
		accounting.EXPECT().GetAccountByPublicID(gomock.Any(), gomock.Any()).Return(&accountingv1.Account{
			PublicId: pubID, Currency: "USD", Balance: 500, Status: "active",
		}, nil)
		rec := doJSON(router, http.MethodGet, "/api/v1/accounts/"+pubID, nil, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var resp map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Equal(t, float64(500), resp["balance"])
	})

	t.Run("GetBalance ok", func(t *testing.T) {
		router, _, accounting, _ := setup(t)
		accounting.EXPECT().GetBalance(gomock.Any(), gomock.Any()).Return(&accountingv1.BalanceResponse{Balance: 9900}, nil)
		rec := doJSON(router, http.MethodGet, "/api/v1/accounts/"+uuid.NewString()+"/balance", nil, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var resp map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Equal(t, float64(9900), resp["balance"])
	})
}

func TestListAccountsByUser(t *testing.T) {
	router, _, accounting, _ := setup(t)
	accounting.EXPECT().ListAccountsByUser(gomock.Any(), gomock.Any()).Return(&accountingv1.ListAccountsResponse{
		Accounts: []*accountingv1.Account{{PublicId: uuid.NewString(), Currency: "IDR"}},
	}, nil)
	rec := doJSON(router, http.MethodGet, "/api/v1/accounts/by-user/"+uuid.NewString(), nil, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var resp map[string][]map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Len(t, resp["accounts"], 1)
}

func TestDeleteAccount(t *testing.T) {
	router, _, accounting, _ := setup(t)
	accounting.EXPECT().DeleteAccount(gomock.Any(), gomock.Any()).Return(&accountingv1.DeleteAccountResponse{}, nil)
	rec := doJSON(router, http.MethodDelete, "/api/v1/accounts/"+uuid.NewString(), nil, nil)
	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func TestGetEntry(t *testing.T) {
	router, _, accounting, _ := setup(t)
	pubID := uuid.NewString()
	accounting.EXPECT().GetEntryByPublicID(gomock.Any(), gomock.Any()).Return(&accountingv1.JournalEntry{
		PublicId: pubID, Reference: "transfer",
		Postings: []*accountingv1.Posting{{AccountId: uuid.NewString(), Amount: 100, Currency: "IDR"}},
	}, nil)
	rec := doJSON(router, http.MethodGet, "/api/v1/ledger/entries/"+pubID, nil, nil)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestExchangeQuote(t *testing.T) {
	router, _, _, exchange := setup(t)
	exchange.EXPECT().Quote(gomock.Any(), gomock.Any()).Return(&exchangev1.QuoteResponse{
		From: "USD", To: "IDR", GrossIn: 1000, NetOut: 154225, FeeOut: 775, Rate: 15500,
	}, nil)

	rec := doJSON(router, http.MethodPost, "/api/v1/exchange/quote", map[string]any{
		"from": "USD", "to": "IDR", "amount": 1000,
	}, nil)

	require.Equal(t, http.StatusOK, rec.Code)
	var resp map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, float64(154225), resp["net_out"])
}

func TestConvert(t *testing.T) {
	t.Run("ok resolves user then converts", func(t *testing.T) {
		router, identity, _, exchange := setup(t)
		userPubID := uuid.NewString()
		userIntID := uuid.NewString()

		identity.EXPECT().GetUserByPublicID(gomock.Any(), gomock.Any()).Return(&identityv1.User{
			Id: userIntID, PublicId: userPubID,
		}, nil)
		exchange.EXPECT().Convert(gomock.Any(), gomock.AssignableToTypeOf(&exchangev1.ConvertRequest{})).
			DoAndReturn(func(_ context.Context, req *exchangev1.ConvertRequest, _ ...grpc.CallOption) (*exchangev1.QuoteResponse, error) {
				assert.Equal(t, userIntID, req.GetUserId()) // internal id resolved at the edge
				assert.Equal(t, "conv-key-1", req.GetIdempotencyKey())
				return &exchangev1.QuoteResponse{From: "USD", To: "IDR", NetOut: 154225}, nil
			})

		rec := doJSON(router, http.MethodPost, "/api/v1/exchange", map[string]any{
			"user_id":         userPubID,
			"from_account_id": uuid.NewString(),
			"to_account_id":   uuid.NewString(),
			"amount":          1000,
		}, map[string]string{"Idempotency-Key": "conv-key-1"})

		assert.Equal(t, http.StatusCreated, rec.Code)
	})

	t.Run("not owner maps gRPC PermissionDenied to 500-class", func(t *testing.T) {
		router, identity, _, exchange := setup(t)
		identity.EXPECT().GetUserByPublicID(gomock.Any(), gomock.Any()).Return(&identityv1.User{
			Id: uuid.NewString(), PublicId: uuid.NewString(),
		}, nil)
		exchange.EXPECT().Convert(gomock.Any(), gomock.Any()).
			Return(nil, status.Error(codes.PermissionDenied, "wallet not owned by user"))

		rec := doJSON(router, http.MethodPost, "/api/v1/exchange", map[string]any{
			"user_id":         uuid.NewString(),
			"from_account_id": uuid.NewString(),
			"to_account_id":   uuid.NewString(),
			"amount":          1000,
		}, nil)
		// PermissionDenied isn't a mapped domain sentinel; it falls through to 500.
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}
