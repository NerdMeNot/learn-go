CREATE TABLE orders (
  id   INTEGER PRIMARY KEY,
  paid INTEGER NOT NULL -- in dollars
);

-- A row in here is money leaving.
CREATE TABLE refunds (
  order_id INTEGER NOT NULL REFERENCES orders,
  amount   INTEGER NOT NULL
);

-- One order, for $40.
INSERT INTO orders (id, paid) VALUES (1, 40);
