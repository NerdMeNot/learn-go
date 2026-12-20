CREATE TABLE users (
    id    bigserial PRIMARY KEY,
    email text UNIQUE NOT NULL
);

CREATE TABLE outbox (
    id       bigserial PRIMARY KEY,
    email    text NOT NULL,
    for_whom text NOT NULL DEFAULT 'emails',
    sent_at  timestamptz
);
