package getwallet

import "context"

// ReadRepository is the port interface for querying wallet read models.
// This is feature-specific and only exposes what this query needs.
type ReadRepository interface {
	// FindById retrieves a wallet by ID from the read model
	FindById(ctx context.Context, walletId string) (*DTO, error)
}
