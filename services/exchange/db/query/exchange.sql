-- name: GetLatestRate :one
SELECT * FROM fx_rates
WHERE base = $1 AND quote = $2
ORDER BY effective_at DESC
LIMIT 1;

-- name: InsertRate :one
INSERT INTO fx_rates (id, base, quote, rate)
VALUES ($1, $2, $3, $4)
RETURNING *;
