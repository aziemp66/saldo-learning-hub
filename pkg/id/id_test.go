package id_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	idpkg "github.com/aziemp66/saldo-learning-hub/pkg/id"
)

func TestNewInternal_IsV7(t *testing.T) {
	got := idpkg.NewInternal()
	assert.Equal(t, 7, int(got.Version()), "internal PKs must be time-ordered UUIDv7")
}

func TestNewPublic_IsV4(t *testing.T) {
	got := idpkg.NewPublic()
	assert.Equal(t, 4, int(got.Version()), "public ids must be random UUIDv4")
}

func TestIDs_AreUnique(t *testing.T) {
	seen := map[string]struct{}{}
	for i := 0; i < 1000; i++ {
		for _, u := range []string{idpkg.NewInternal().String(), idpkg.NewPublic().String()} {
			_, dup := seen[u]
			assert.False(t, dup, "minted a duplicate id: %s", u)
			seen[u] = struct{}{}
		}
	}
}
