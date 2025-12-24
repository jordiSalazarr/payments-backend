package listwallets

import "context"

// ReadRepository is the port interface for querying wallet lists.
// This is feature-specific and only exposes what this query needs.
type ReadRepository interface {
	// List retrieves wallets with optional filtering and pagination
	List(ctx context.Context, userId string, limit, offset int) ([]WalletDTO, int, error)
}
