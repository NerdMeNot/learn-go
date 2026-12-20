-- name: AddCustomer :one
INSERT INTO customers (email, name, city)
VALUES ($1, $2, $3)
RETURNING id;

-- name: CustomerByEmail :one
SELECT * FROM customers
WHERE email = $1;

-- name: ListCustomers :many
SELECT name, city FROM customers
ORDER BY name;
