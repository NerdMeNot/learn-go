-- name: CountActive :one
SELECT count(*) FROM users
WHERE active = true;
