package postgres

import (
	"github.com/aziemp66/saldo-learning-hub/services/identity/internal/domain"
	"github.com/aziemp66/saldo-learning-hub/services/identity/internal/platform/db/sqlcgen"
)

// toDomainUser maps a generated row to the pure domain type.
func toDomainUser(r sqlcgen.User) domain.User {
	return domain.User{
		ID:        r.ID,
		PublicID:  r.PublicID,
		Email:     r.Email,
		FullName:  r.FullName,
		CreatedAt: r.CreatedAt.Time,
		UpdatedAt: r.UpdatedAt.Time,
	}
}
