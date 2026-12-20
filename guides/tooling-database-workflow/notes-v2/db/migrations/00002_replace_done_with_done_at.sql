-- +goose Up
-- A note now records when it was done, not just whether.
ALTER TABLE notes ADD COLUMN done_at DATETIME;
UPDATE notes SET done_at = CURRENT_TIMESTAMP WHERE done;
ALTER TABLE notes DROP COLUMN done;

-- +goose Down
ALTER TABLE notes ADD COLUMN done BOOLEAN NOT NULL DEFAULT FALSE;
UPDATE notes SET done = TRUE WHERE done_at IS NOT NULL;
ALTER TABLE notes DROP COLUMN done_at;
