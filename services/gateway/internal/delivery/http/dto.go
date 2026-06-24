package http

// Request/response DTOs for the REST edge. They expose ONLY public ids and
// human fields — internal v7 ids never appear in the gateway's JSON contract.

// --- users ---

type createUserRequest struct {
	Email    string `json:"email" binding:"required,email"`
	FullName string `json:"full_name" binding:"required"`
}

type updateUserRequest struct {
	FullName string `json:"full_name" binding:"required"`
}

type userResponse struct {
	PublicID  string `json:"id"`
	Email     string `json:"email"`
	FullName  string `json:"full_name"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// --- accounts ---

type createAccountRequest struct {
	UserID   string `json:"user_id" binding:"required,uuid"` // user public id
	Currency string `json:"currency" binding:"required"`
}

type accountResponse struct {
	PublicID  string `json:"id"`
	UserID    string `json:"user_id"` // upstream returns the internal user id
	Currency  string `json:"currency"`
	Balance   int64  `json:"balance"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

type balanceResponse struct {
	Balance int64 `json:"balance"`
}

// --- ledger ---

type postingInputDTO struct {
	AccountID string `json:"account_id" binding:"required,uuid"` // account public id
	Amount    int64  `json:"amount"`
	Currency  string `json:"currency"`
}

type postEntryRequest struct {
	Reference string            `json:"reference" binding:"required"`
	Postings  []postingInputDTO `json:"postings" binding:"required,min=2,dive"`
}

type postingResponse struct {
	AccountID string `json:"account_id"`
	Amount    int64  `json:"amount"`
	Currency  string `json:"currency"`
}

type entryResponse struct {
	PublicID  string            `json:"id"`
	Reference string            `json:"reference"`
	Postings  []postingResponse `json:"postings"`
	CreatedAt string            `json:"created_at"`
}

// --- exchange ---

type quoteRequest struct {
	From   string `json:"from" binding:"required"`
	To     string `json:"to" binding:"required"`
	Amount int64  `json:"amount" binding:"required"`
}

type quoteResponse struct {
	From    string  `json:"from"`
	To      string  `json:"to"`
	GrossIn int64   `json:"gross_in"`
	NetOut  int64   `json:"net_out"`
	FeeOut  int64   `json:"fee_out"`
	Rate    float64 `json:"rate"`
}

type convertRequest struct {
	UserID        string `json:"user_id" binding:"required,uuid"`
	FromAccountID string `json:"from_account_id" binding:"required,uuid"`
	ToAccountID   string `json:"to_account_id" binding:"required,uuid"`
	Amount        int64  `json:"amount" binding:"required"`
}
