package http

import (
	"strconv"

	"github.com/gin-gonic/gin"

	accountingv1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/accounting"
	exchangev1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/exchange"
	identityv1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/identity"
)

// toUserResponse maps the gRPC User to the public REST DTO (public id only).
func toUserResponse(u *identityv1.User) userResponse {
	return userResponse{
		PublicID:  u.GetPublicId(),
		Email:     u.GetEmail(),
		FullName:  u.GetFullName(),
		CreatedAt: u.GetCreatedAt(),
		UpdatedAt: u.GetUpdatedAt(),
	}
}

func toAccountResponse(a *accountingv1.Account) accountResponse {
	return accountResponse{
		PublicID:  a.GetPublicId(),
		UserID:    a.GetUserId(),
		Currency:  a.GetCurrency(),
		Balance:   a.GetBalance(),
		Status:    a.GetStatus(),
		CreatedAt: a.GetCreatedAt(),
	}
}

func toEntryResponse(e *accountingv1.JournalEntry) entryResponse {
	postings := make([]postingResponse, 0, len(e.GetPostings()))
	for _, p := range e.GetPostings() {
		postings = append(postings, postingResponse{
			AccountID: p.GetAccountId(), Amount: p.GetAmount(), Currency: p.GetCurrency(),
		})
	}
	return entryResponse{
		PublicID:  e.GetPublicId(),
		Reference: e.GetReference(),
		Postings:  postings,
		CreatedAt: e.GetCreatedAt(),
	}
}

func toQuoteResponse(q *exchangev1.QuoteResponse) quoteResponse {
	return quoteResponse{
		From:    q.GetFrom(),
		To:      q.GetTo(),
		GrossIn: q.GetGrossIn(),
		NetOut:  q.GetNetOut(),
		FeeOut:  q.GetFeeOut(),
		Rate:    q.GetRate(),
	}
}

// pageSize parses ?page= and ?size= query params with sane defaults.
func pageSize(c *gin.Context) (page, size int32) {
	page = int32(atoiDefault(c.Query("page"), 1))
	size = int32(atoiDefault(c.Query("size"), 20))
	return page, size
}

func atoiDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}
