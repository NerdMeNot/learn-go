-- name: AddKey :exec
INSERT INTO api_keys (owner, key) VALUES ($1, $2);

-- name: KeyFor :one
SELECT key FROM api_keys WHERE owner = $1;

-- name: CountKeys :one
SELECT count(*) FROM api_keys WHERE owner = $1;
