package transfer

import "context"

// Repository defines the interface for Transfer aggregate persistence (write model)
// This is a port in hexagonal architecture
type Repository interface {
	// Save persists the transfer aggregate events
	Save(ctx context.Context, transfer *Transfer) error

	// Load reconstructs a transfer from its event stream
	Load(ctx context.Context, transferID string) (*Transfer, error)

	// Exists checks if a transfer exists
	Exists(ctx context.Context, transferID string) (bool, error)
}
