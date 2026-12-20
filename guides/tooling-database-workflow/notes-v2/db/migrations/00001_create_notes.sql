-- +goose Up
CREATE TABLE notes (
    id         INTEGER PRIMARY KEY,
    title      TEXT     NOT NULL,
    body       TEXT     NOT NULL DEFAULT '',
    done       BOOLEAN  NOT NULL DEFAULT FALSE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE notes;
