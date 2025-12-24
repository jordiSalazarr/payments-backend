-- Migration: Create transfers_read table for Transfer read model
-- This table stores the projection of transfer events for query purposes

CREATE TABLE IF NOT EXISTS transfers_read (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    category VARCHAR(50) NOT NULL,
    amount INTEGER NOT NULL,
    currency VARCHAR(3) NOT NULL,
    from_wallet_id UUID NOT NULL,
    to_wallet_id UUID NOT NULL,
    status VARCHAR(20) NOT NULL,
    direction VARCHAR(10) NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    completed_at TIMESTAMP NULL
);

-- Indexes for common queries
CREATE INDEX IF NOT EXISTS idx_transfers_from_wallet ON transfers_read(from_wallet_id);
CREATE INDEX IF NOT EXISTS idx_transfers_to_wallet ON transfers_read(to_wallet_id);
CREATE INDEX IF NOT EXISTS idx_transfers_status ON transfers_read(status);
CREATE INDEX IF NOT EXISTS idx_transfers_created_at ON transfers_read(created_at DESC);

-- Composite index for wallet transfers
CREATE INDEX IF NOT EXISTS idx_transfers_wallet_created ON transfers_read(from_wallet_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_transfers_wallet_to_created ON transfers_read(to_wallet_id, created_at DESC);

COMMENT ON TABLE transfers_read IS 'Read model for transfer queries (CQRS projection)';
COMMENT ON COLUMN transfers_read.id IS 'Transfer aggregate ID';
COMMENT ON COLUMN transfers_read.status IS 'Transfer status: CREATED, PENDING, COMPLETED, FAILED';
COMMENT ON COLUMN transfers_read.direction IS 'Transfer direction: INCOME or EXPENSE';
COMMENT ON COLUMN transfers_read.category IS 'Transfer category: FOOD, HOUSE, SUPERMARKET, ANIMALS, LEISURE';
