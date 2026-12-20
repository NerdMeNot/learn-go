CREATE TABLE users (
  id     bigint  GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  email  text    NOT NULL,
  active boolean NOT NULL DEFAULT true
);

-- December: renamed.
ALTER TABLE users RENAME COLUMN active TO enabled;
