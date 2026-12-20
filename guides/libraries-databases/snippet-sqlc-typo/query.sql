-- name: CreateBook :one
INSERT INTO books (title, author, year, rating)
VALUES (?, ?, ?, ?)
RETURNING *;

-- name: GetBook :one
SELECT * FROM books
WHERE id = ?;

-- name: BooksSince :many
SELECT * FROM books
WHERE yaer >= ?
ORDER BY year;

-- name: CountByAuthor :many
SELECT author, count(*) AS books
FROM books
GROUP BY author
ORDER BY author;
