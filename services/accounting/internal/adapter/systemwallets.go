package adapter

import (
	"github.com/google/uuid"

	"github.com/aziemp66/saldo-learning-hub/services/accounting/internal/domain"
)

// systemWallets maps the reserved per-currency wallet UUIDs seeded in
// 0002_fx_systemwallets.up.sql.
type systemWallets struct {
	suspense  map[string]uuid.UUID
	feeIncome map[string]uuid.UUID
}

// NewSystemWallets builds the resolver for the seeded FX-suspense and fee-income
// wallets.
func NewSystemWallets() domain.SystemWallets {
	return &systemWallets{
		suspense: map[string]uuid.UUID{
			"USD": uuid.MustParse("00000000-0000-0000-0000-0000000000f1"),
			"EUR": uuid.MustParse("00000000-0000-0000-0000-0000000000f2"),
			"IDR": uuid.MustParse("00000000-0000-0000-0000-0000000000f3"),
		},
		feeIncome: map[string]uuid.UUID{
			"USD": uuid.MustParse("00000000-0000-0000-0000-0000000000e1"),
			"EUR": uuid.MustParse("00000000-0000-0000-0000-0000000000e2"),
			"IDR": uuid.MustParse("00000000-0000-0000-0000-0000000000e3"),
		},
	}
}

func (s *systemWallets) Suspense(c string) (uuid.UUID, bool)  { id, ok := s.suspense[c]; return id, ok }
func (s *systemWallets) FeeIncome(c string) (uuid.UUID, bool) { id, ok := s.feeIncome[c]; return id, ok }
