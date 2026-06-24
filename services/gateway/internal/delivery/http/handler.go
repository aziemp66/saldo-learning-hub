// Package http: the Handler wires the upstream gRPC clients to Gin routes.
package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	accountingv1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/accounting"
	exchangev1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/exchange"
	identityv1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/identity"
)

// Handler holds the upstream gRPC clients the REST edge fans out to. It depends
// on the generated client interfaces, so tests inject mocks.
type Handler struct {
	identity   identityv1.IdentityClient
	accounting accountingv1.AccountingClient
	exchange   exchangev1.ExchangeClient
}

// NewHandler builds the REST handler over the three upstream clients.
func NewHandler(identity identityv1.IdentityClient, accounting accountingv1.AccountingClient, exchange exchangev1.ExchangeClient) *Handler {
	return &Handler{identity: identity, accounting: accounting, exchange: exchange}
}

const headerIdempotencyKey = "Idempotency-Key"

// --- users ---

func (h *Handler) CreateUser(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Code: "invalid_request", Message: err.Error()})
		return
	}
	u, err := h.identity.CreateUser(outgoingContext(c), &identityv1.CreateUserRequest{
		Email: req.Email, FullName: req.FullName,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toUserResponse(u))
}

func (h *Handler) GetUser(c *gin.Context) {
	u, err := h.identity.GetUserByPublicID(outgoingContext(c), &identityv1.GetUserByPublicIDRequest{
		PublicId: c.Param("id"),
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, toUserResponse(u))
}

func (h *Handler) ListUsers(c *gin.Context) {
	page, size := pageSize(c)
	resp, err := h.identity.ListUsers(outgoingContext(c), &identityv1.ListUsersRequest{Page: page, Size: size})
	if err != nil {
		writeError(c, err)
		return
	}
	out := make([]userResponse, 0, len(resp.GetUsers()))
	for _, u := range resp.GetUsers() {
		out = append(out, toUserResponse(u))
	}
	c.JSON(http.StatusOK, gin.H{"users": out})
}

func (h *Handler) UpdateUser(c *gin.Context) {
	var req updateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Code: "invalid_request", Message: err.Error()})
		return
	}
	// Resolve public id -> internal id (UpdateUser takes the internal id).
	u, err := h.identity.GetUserByPublicID(outgoingContext(c), &identityv1.GetUserByPublicIDRequest{PublicId: c.Param("id")})
	if err != nil {
		writeError(c, err)
		return
	}
	updated, err := h.identity.UpdateUser(outgoingContext(c), &identityv1.UpdateUserRequest{
		Id: u.GetId(), FullName: req.FullName,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, toUserResponse(updated))
}

func (h *Handler) DeleteUser(c *gin.Context) {
	u, err := h.identity.GetUserByPublicID(outgoingContext(c), &identityv1.GetUserByPublicIDRequest{PublicId: c.Param("id")})
	if err != nil {
		writeError(c, err)
		return
	}
	if _, err := h.identity.DeleteUser(outgoingContext(c), &identityv1.DeleteUserRequest{Id: u.GetId()}); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// --- accounts ---

func (h *Handler) CreateAccount(c *gin.Context) {
	var req createAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Code: "invalid_request", Message: err.Error()})
		return
	}
	acc, err := h.accounting.CreateAccount(outgoingContext(c), &accountingv1.CreateAccountRequest{
		UserPublicId: req.UserID, Currency: req.Currency,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toAccountResponse(acc))
}

func (h *Handler) GetAccount(c *gin.Context) {
	acc, err := h.accounting.GetAccountByPublicID(outgoingContext(c), &accountingv1.GetAccountByPublicIDRequest{
		PublicId: c.Param("id"),
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, toAccountResponse(acc))
}

func (h *Handler) ListAccountsByUser(c *gin.Context) {
	page, size := pageSize(c)
	resp, err := h.accounting.ListAccountsByUser(outgoingContext(c), &accountingv1.ListAccountsByUserRequest{
		UserPublicId: c.Param("user_id"), Page: page, Size: size,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	out := make([]accountResponse, 0, len(resp.GetAccounts()))
	for _, a := range resp.GetAccounts() {
		out = append(out, toAccountResponse(a))
	}
	c.JSON(http.StatusOK, gin.H{"accounts": out})
}

func (h *Handler) GetBalance(c *gin.Context) {
	resp, err := h.accounting.GetBalance(outgoingContext(c), &accountingv1.GetBalanceRequest{PublicId: c.Param("id")})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, balanceResponse{Balance: resp.GetBalance()})
}

func (h *Handler) DeleteAccount(c *gin.Context) {
	if _, err := h.accounting.DeleteAccount(outgoingContext(c), &accountingv1.DeleteAccountRequest{PublicId: c.Param("id")}); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// --- ledger ---

func (h *Handler) PostEntry(c *gin.Context) {
	var req postEntryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Code: "invalid_request", Message: err.Error()})
		return
	}
	postings := make([]*accountingv1.PostingInput, 0, len(req.Postings))
	for _, p := range req.Postings {
		postings = append(postings, &accountingv1.PostingInput{
			AccountId: p.AccountID, Amount: p.Amount, Currency: p.Currency,
		})
	}
	entry, err := h.accounting.PostEntry(outgoingContext(c), &accountingv1.PostEntryRequest{
		Reference:      req.Reference,
		IdempotencyKey: c.GetHeader(headerIdempotencyKey),
		Postings:       postings,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toEntryResponse(entry))
}

func (h *Handler) GetEntry(c *gin.Context) {
	entry, err := h.accounting.GetEntryByPublicID(outgoingContext(c), &accountingv1.GetEntryByPublicIDRequest{
		PublicId: c.Param("id"),
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, toEntryResponse(entry))
}

// --- exchange ---

func (h *Handler) Quote(c *gin.Context) {
	var req quoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Code: "invalid_request", Message: err.Error()})
		return
	}
	q, err := h.exchange.Quote(outgoingContext(c), &exchangev1.QuoteRequest{
		From: req.From, To: req.To, Amount: req.Amount,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, toQuoteResponse(q))
}

// Convert resolves the user's public id to the internal id Identity owns, then
// asks Exchange to price and commit the conversion between the user's wallets.
func (h *Handler) Convert(c *gin.Context) {
	var req convertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Code: "invalid_request", Message: err.Error()})
		return
	}
	user, err := h.identity.GetUserByPublicID(outgoingContext(c), &identityv1.GetUserByPublicIDRequest{PublicId: req.UserID})
	if err != nil {
		writeError(c, err)
		return
	}
	q, err := h.exchange.Convert(outgoingContext(c), &exchangev1.ConvertRequest{
		UserId:              user.GetId(),
		FromAccountPublicId: req.FromAccountID,
		ToAccountPublicId:   req.ToAccountID,
		Amount:              req.Amount,
		IdempotencyKey:      c.GetHeader(headerIdempotencyKey),
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toQuoteResponse(q))
}
