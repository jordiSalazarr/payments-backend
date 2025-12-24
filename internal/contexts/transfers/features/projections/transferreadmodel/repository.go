package transferreadmodel

import "context"

// Repository defines the interface for transfer read model persistence
// This is separate from the write model repository
type Repository interface {
	// Insert creates a new transfer read model
	Insert(ctx context.Context, model *Model) error

	// Update updates an existing transfer read model
	Update(ctx context.Context, transferID string, updateFn func(*Model)) error

	// GetByID retrieves a transfer by ID
	GetByID(ctx context.Context, transferID string) (*Model, error)

	// GetByWallet retrieves all transfers for a wallet
	GetByWallet(ctx context.Context, walletID string) ([]*Model, error)

	// Delete removes a transfer read model (if needed)
	Delete(ctx context.Context, transferID string) error
}
