CREATE TABLE api_keys (
  id    bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  owner text   NOT NULL,
  key   text   NOT NULL
);
