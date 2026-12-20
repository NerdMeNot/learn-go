-- name: CreateBook :one
INSERT INTO books (title, author, year, rating)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetBook :one
SELECT * FROM books
WHERE id = $1;

-- name: BooksSince :many
SELECT * FROM books
WHERE year >= $1
ORDER BY year;

-- name: CountByAuthor :many
SELECT author, count(*) AS books
FROM books
GROUP BY author
ORDER BY author;
