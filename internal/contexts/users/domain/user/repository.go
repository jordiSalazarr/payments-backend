package user

import "context"

// Repository defines the interface for persisting and retrieving User aggregates.
// This is a domain repository interface - implementations belong in the infrastructure layer.
//
// Note: This is for the write model (event-sourced). Read models have their own repositories.
type Repository interface {
	// Save persists a User aggregate by appending its uncommitted events to the event store
	Save(ctx context.Context, user *User) error

	// Load reconstructs a User aggregate from its event stream
	Load(ctx context.Context, userID string) (*User, error)

	// ExistsByEmail checks if a user with the given email already exists
	// This is used for uniqueness validation
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}
