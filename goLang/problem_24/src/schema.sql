-- PROVIDED: the tests run this before each test (drops and recreates everything).
DROP TABLE IF EXISTS accounts, on_call, events, payments CASCADE;

CREATE TABLE accounts (
  id            bigint PRIMARY KEY,
  balance_paise bigint NOT NULL
);

CREATE TABLE on_call (
  shift_id text    NOT NULL,
  doctor   text    NOT NULL,
  on_call  boolean NOT NULL,
  PRIMARY KEY (shift_id, doctor)
);

CREATE TABLE events (
  id         bigserial   PRIMARY KEY,
  user_id    bigint      NOT NULL,
  type       text        NOT NULL,          -- 'view' (most), 'purchase', 'refund' (~1%)
  payload    jsonb       NOT NULL,          -- e.g. {"sku": "SKU-123", "qty": 2}
  created_at timestamptz NOT NULL
);

CREATE TABLE payments (
  id              bigserial PRIMARY KEY,
  idempotency_key text      NOT NULL UNIQUE,
  user_id         bigint    NOT NULL,
  amount_paise    bigint    NOT NULL CHECK (amount_paise > 0),
  created_at      timestamptz NOT NULL DEFAULT now()
);
