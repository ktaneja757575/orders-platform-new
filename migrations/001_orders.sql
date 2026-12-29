-- the table: like an empty spreadsheet with fixed columns
CREATE TABLE orders (
  id         SERIAL PRIMARY KEY,                 -- 1, 2, 3... chosen by the database
  item       TEXT NOT NULL,                      -- must have a value
  status     TEXT NOT NULL DEFAULT 'NEW',        -- NEW if we do not say otherwise
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()  -- date and time, filled in for us
);

-- an index: like the index of a book, to find orders by status quickly
CREATE INDEX orders_status_idx ON orders (status);