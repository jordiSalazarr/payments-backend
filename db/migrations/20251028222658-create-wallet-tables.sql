-- +migrate Up

CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE IF NOT EXISTS accounts_read (
  id               UUID PRIMARY KEY,
  user_id          UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  title            TEXT NOT NULL,
  balance_amount   BIGINT NOT NULL DEFAULT 0,
  balance_currency CHAR(3) NOT NULL DEFAULT 'EUR',
  created_at       TIMESTAMPTZ NOT NULL,
  updated_at       TIMESTAMPTZ NOT NULL,
  version          BIGINT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_accounts_read_user_id
  ON accounts_read (user_id);

CREATE INDEX IF NOT EXISTS idx_accounts_read_title_trgm
  ON accounts_read USING GIN (title gin_trgm_ops);


CREATE TABLE IF NOT EXISTS account_movements_read (
  id         UUID PRIMARY KEY,
  account_id UUID NOT NULL REFERENCES accounts_read(id) ON DELETE CASCADE,
  kind       account_movement_kind NOT NULL,
  amount     BIGINT NOT NULL,
  currency   CHAR(3) NOT NULL DEFAULT 'EUR',
  created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_movements_account_time
  ON account_movements_read (account_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_movements_kind
  ON account_movements_read (kind);

CREATE OR REPLACE VIEW accounts_user_totals AS
SELECT
  ar.user_id,
  ar.balance_currency AS currency,
  SUM(ar.balance_amount) AS total_amount
FROM accounts_read ar
GROUP BY ar.user_id, ar.balance_currency;

-- +migrate Down

DROP VIEW IF EXISTS accounts_user_totals;

DROP INDEX IF EXISTS idx_movements_kind;
DROP INDEX IF EXISTS idx_movements_account_time;
DROP TABLE IF EXISTS account_movements_read;

DROP INDEX IF EXISTS idx_accounts_read_title_trgm;
DROP INDEX IF EXISTS idx_accounts_read_user_id;
DROP TABLE IF EXISTS accounts_read;


