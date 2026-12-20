-- name: AddOrder :exec
INSERT INTO orders (customer, total_cents) VALUES ($1, $2);

-- name: BiggestOrder :one
SELECT max(total_cents)::integer AS cents FROM orders
WHERE customer = $1;
