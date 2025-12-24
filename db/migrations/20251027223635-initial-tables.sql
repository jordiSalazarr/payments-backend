-- +migrate Up

-- Tabla de offsets de los proyectores
CREATE TABLE IF NOT EXISTS projection_offsets (
  projector_name   TEXT PRIMARY KEY,
  last_commit_pos  BIGINT NOT NULL DEFAULT 0,
  updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Tabla de deduplicación (idempotencia fuerte)
CREATE TABLE IF NOT EXISTS processed_events (
  projector_name   TEXT NOT NULL,
  event_id         UUID NOT NULL,
  processed_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (projector_name, event_id)
);

-- Tabla de usuarios
CREATE TABLE IF NOT EXISTS users (
  id          UUID PRIMARY KEY,
  name        TEXT NOT NULL,
  mail        TEXT NOT NULL UNIQUE,
  password    TEXT NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Índice opcional para búsquedas por mail
CREATE INDEX IF NOT EXISTS idx_users_mail ON users(mail);

-- +migrate Down

DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS processed_events;
DROP TABLE IF EXISTS projection_offsets;
