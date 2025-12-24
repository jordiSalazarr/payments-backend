package listfriendships

import "context"

// ReadRepository defines the contract for querying friendship read models
type ReadRepository interface {
	// ListByUserID retrieves friendships for a user with optional filtering
	ListByUserID(ctx context.Context, userID string, filter *Filter) ([]*FriendshipDTO, error)
}

// Filter contains optional query parameters for listing friendships
type Filter struct {
	Limit  *int
	Offset *int
	Status *string // "pending", "accepted", "revoked", or nil for all
}
