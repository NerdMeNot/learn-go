CREATE TABLE IF NOT EXISTS users (
	id    INTEGER PRIMARY KEY,
	email TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS jobs (
	id           INTEGER PRIMARY KEY,
	user_id      INTEGER NOT NULL REFERENCES users (id),
	email        TEXT    NOT NULL,
	status       TEXT    NOT NULL DEFAULT 'queued', -- queued, running, done, dead
	attempts     INTEGER NOT NULL DEFAULT 0,
	worker       TEXT,                              -- who claimed it last
	locked_until INTEGER,                           -- unix ms: the lease on a running job
	run_at       INTEGER NOT NULL DEFAULT 0,        -- unix ms: not before this
	last_error   TEXT
);
