package getuser

import "context"

// ReadRepository defines the contract for querying user read models.
// This is specific to the GetUser feature and only includes the methods it needs.
// Following the Interface Segregation Principle - features define their own interfaces.
type ReadRepository interface {
	// GetByEmail retrieves a user by email address
	GetByEmail(ctx context.Context, email string) (*UserDTO, error)
}
