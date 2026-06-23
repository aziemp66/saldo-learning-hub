// Package id mints the dual-ID scheme: UUIDv7 for internal surrogate PKs and
// UUIDv4 for public-facing identifiers exposed in APIs/URLs.
package id

import "github.com/google/uuid"

// NewInternal returns a time-ordered UUIDv7 for INTERNAL surrogate PKs
// (accounts, journal_entries, postings, ...). The time prefix gives B-tree
// insert locality on the write-heavy ledger path. Ordering is approximate and
// is NEVER the source of truth -- use created_at / sequence for that.
func NewInternal() uuid.UUID {
	v, err := uuid.NewV7() // requires google/uuid v1.6+
	if err != nil {
		panic("id: NewV7 failed: " + err.Error()) // entropy failure is unrecoverable
	}
	return v
}

// NewPublic returns a random UUIDv4 for PUBLIC-facing identifiers exposed in
// APIs/URLs (account public_id, transfer ids). Random => leaks neither creation
// time nor throughput.
func NewPublic() uuid.UUID { return uuid.New() }
