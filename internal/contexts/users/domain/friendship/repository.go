package friendship

import "context"

// Repository defines the contract for persisting and retrieving Friendship aggregates.
// This is a port in hexagonal architecture - implementations are adapters in infrastructure layer.
type Repository interface {
	// Save persists a friendship aggregate by appending its uncommitted events to the event store
	Save(ctx context.Context, friendship *Friendship) error

	// Load reconstructs a friendship aggregate from its event history
	Load(ctx context.Context, friendshipID string) (*Friendship, error)

	// Exists checks if a friendship exists between two users
	Exists(ctx context.Context, userID, friendID string) (bool, error)
}
