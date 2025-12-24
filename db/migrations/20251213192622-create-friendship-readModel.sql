-- +migrate Up
CREATE TABLE IF NOT EXISTS friendships (
    id            UUID PRIMARY KEY,
    user_id       UUID NOT NULL,
    friend_id     UUID NOT NULL,
    status        TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL,

    -- optional but recommended: prevent self-friendship
    CONSTRAINT friendships_no_self CHECK (user_id <> friend_id)
);

-- indexes for common read patterns
CREATE INDEX IF NOT EXISTS idx_friendships_user_id
    ON friendships (user_id);

CREATE INDEX IF NOT EXISTS idx_friendships_friend_id
    ON friendships (friend_id);

CREATE INDEX IF NOT EXISTS idx_friendships_status
    ON friendships (status);


-- +migrate Down
DROP TABLE IF EXISTS friendships;
