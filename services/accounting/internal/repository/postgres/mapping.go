package postgres

import (
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/domain"
	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/platform/db/sqlcgen"
)

func toDomainAccount(r sqlcgen.Account) domain.Account {
	return domain.Account{
		ID:        r.ID,
		PublicID:  r.PublicID,
		UserID:    r.UserID,
		Currency:  r.Currency,
		Status:    r.Status,
		CreatedAt: r.CreatedAt.Time,
	}
}

func toDomainPosting(r sqlcgen.Posting) domain.Posting {
	return domain.Posting{
		ID:        r.ID,
		EntryID:   r.EntryID,
		AccountID: r.AccountID,
		Amount:    r.Amount,
		Currency:  r.Currency,
		CreatedAt: r.CreatedAt.Time,
	}
}

func toDomainEntry(r sqlcgen.JournalEntry) domain.JournalEntry {
	return domain.JournalEntry{
		ID:             r.ID,
		PublicID:       r.PublicID,
		Reference:      r.Reference,
		Currency:       r.Currency,
		IdempotencyKey: r.IdempotencyKey.String,
		CreatedAt:      r.CreatedAt.Time,
	}
}
