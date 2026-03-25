-- name: SaveTransaction :exec
INSERT INTO transactions (id, masked_pan, amount, currency, auth_result, auth_code, error_detail, timestamp)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: FindTransactionByID :one
SELECT id, masked_pan, amount, currency, auth_result, auth_code, error_detail, timestamp
FROM transactions
WHERE id = ?;

-- name: ListTransactions :many
SELECT id, masked_pan, amount, currency, auth_result, auth_code, error_detail, timestamp
FROM transactions
ORDER BY timestamp DESC;
