
-- +migrate Up
CREATE TABLE IF NOT EXISTS unique_mails (
    mail TEXT NOT NULL UNIQUE
);
-- +migrate Down
