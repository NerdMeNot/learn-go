-- +goose Up
CREATE TABLE books (
  id     INTEGER PRIMARY KEY,
  title  TEXT    NOT NULL,
  author TEXT    NOT NULL,
  year   INTEGER NOT NULL
);

-- +goose Down
DROP TABLE books;
