-- +goose Up
ALTER TABLE books ADD COLUMN isbn TEXT;
CREATE UNIQUE INDEX books_isbn ON books (isbn);

-- +goose Down
DROP INDEX books_isbn;
ALTER TABLE books DROP COLUMN isbn;
