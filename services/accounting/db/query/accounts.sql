-- name: CreateAccount :one
INSERT INTO accounts (id, public_id, user_id, currency)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetAccount :one
SELECT * FROM accounts WHERE id = $1;

-- name: GetAccountByPublicID :one
SELECT * FROM accounts WHERE public_id = $1;

-- name: GetAccountForUpdate :one
-- Row lock taken inside the money-movement tx; every concurrent writer to this
-- account contends on it, so the balance check that follows cannot race.
SELECT * FROM accounts WHERE id = $1 FOR UPDATE;

-- name: ListAccounts :many
SELECT * FROM accounts ORDER BY created_at DESC LIMIT $1 OFFSET $2;

-- name: ListAccountsByUser :many
SELECT * FROM accounts WHERE user_id = $1
ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: DeleteAccount :exec
DELETE FROM accounts WHERE id = $1;

-- name: GetAccountBalance :one
SELECT COALESCE(SUM(amount), 0)::BIGINT AS balance
FROM postings WHERE account_id = $1;
