// Package validate exposes a single shared go-playground validator for use
// outside HTTP binding (usecase invariants, workers, CLI).
package validate

import "github.com/go-playground/validator/v10"

// V is a single shared validator. It caches struct reflection and is safe for
// concurrent use, so we build it once.
var V = validator.New(validator.WithRequiredStructEnabled())

// Struct validates s against its validate tags.
func Struct(s any) error { return V.Struct(s) }
