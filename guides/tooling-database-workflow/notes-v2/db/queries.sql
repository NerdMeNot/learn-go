-- name: CreateNote :one
INSERT INTO notes (title, body) VALUES (?, ?)
RETURNING *;

-- name: GetNote :one
SELECT * FROM notes WHERE id = ?;

-- name: ListNotes :many
SELECT * FROM notes ORDER BY id;

-- name: ListOpen :many
SELECT id, title FROM notes WHERE done_at IS NULL ORDER BY id;

-- name: MarkDone :execrows
UPDATE notes SET done_at = CURRENT_TIMESTAMP
WHERE id = ? AND done_at IS NULL;

-- name: DeleteNote :exec
DELETE FROM notes WHERE id = ?;
