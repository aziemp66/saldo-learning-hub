package validate_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aziemp66/saldo-learning-hub/pkg/validate"
)

type sample struct {
	Email string `validate:"required,email"`
}

func TestStruct(t *testing.T) {
	require.NoError(t, validate.Struct(sample{Email: "a@x.com"}))

	assert.Error(t, validate.Struct(sample{Email: ""}), "empty must fail required")
	assert.Error(t, validate.Struct(sample{Email: "not-an-email"}), "malformed must fail email")
}
