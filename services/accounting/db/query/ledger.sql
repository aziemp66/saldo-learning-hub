-- name: CreateJournalEntry :one
INSERT INTO journal_entries (id, public_id, reference, currency, idempotency_key)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: CreatePosting :one
INSERT INTO postings (id, entry_id, account_id, amount, currency)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetJournalEntry :one
SELECT * FROM journal_entries WHERE id = $1;

-- name: GetJournalEntryByPublicID :one
SELECT * FROM journal_entries WHERE public_id = $1;

-- name: GetJournalEntryByIdempotencyKey :one
SELECT * FROM journal_entries WHERE idempotency_key = $1;

-- name: ListPostingsByEntry :many
SELECT * FROM postings WHERE entry_id = $1 ORDER BY created_at;

-- name: ListPostingsByAccount :many
SELECT * FROM postings WHERE account_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;
