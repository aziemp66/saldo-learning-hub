//go:build tools

// Package tools pins build-time tool dependencies so `go run`/`make mocks`
// resolve a reproducible mockgen version across the whole workspace. It is never
// compiled into any binary (guarded by the `tools` build tag).
package tools

import (
	_ "go.uber.org/mock/mockgen"
)
