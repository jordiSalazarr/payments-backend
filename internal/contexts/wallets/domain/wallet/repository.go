package wallet

import "context"

// Repository is the port interface for persisting and loading Wallet aggregates.
// This follows hexagonal architecture - the domain defines the interface,
// and infrastructure provides the implementation.
type Repository interface {
	// Save persists all new events from the wallet aggregate
	Save(ctx context.Context, wallet *Wallet) error

	// Load reconstructs a wallet aggregate from its event history
	Load(ctx context.Context, walletId string) (*Wallet, error)

	// Exists checks if a wallet exists for a given user
	ExistsByUserId(ctx context.Context, userId string) (bool, error)
}
