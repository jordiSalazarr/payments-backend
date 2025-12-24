package persistence

import (
	"context"
	"database/sql"

	"payments.jordilaia.app/internal/contexts/users/domain/friendship"
	"payments.jordilaia.app/internal/shared/domain"
	shared "payments.jordilaia.app/internal/shared/infrastructure/eventstore"
)

// FriendshipRepository is the event-sourced repository for Friendship aggregates
type FriendshipRepository struct {
	eventStore shared.EventStore
	db         *sql.DB
}

// NewFriendshipRepository creates a new event-sourced Friendship repository
func NewFriendshipRepository(eventStore shared.EventStore, db *sql.DB) *FriendshipRepository {
	return &FriendshipRepository{
		eventStore: eventStore,
		db:         db,
	}
}

// Save persists a Friendship aggregate by appending its uncommitted events to the event store
func (r *FriendshipRepository) Save(ctx context.Context, f *friendship.Friendship) error {
	// Get uncommitted events from aggregate
	domainEvents := f.PullChanges()
	if len(domainEvents) == 0 {
		return nil // Nothing to save
	}
	// Append events to stream
	streamID := domain.FriendshipStream(f.ID()).String()
	return r.eventStore.Append(ctx, streamID, domainEvents)
}

// Load reconstructs a Friendship aggregate from its event stream
func (r *FriendshipRepository) Load(ctx context.Context, friendshipID string) (*friendship.Friendship, error) {
	// Load events from stream
	streamID := domain.FriendshipStream(friendshipID).String()
	events, err := r.eventStore.Load(ctx, streamID)
	if err != nil {
		return nil, err
	}

	if len(events) == 0 {
		return nil, friendship.ErrFriendshipNotFound
	}

	// Reconstruct aggregate from history
	f := &friendship.Friendship{}
	if err := f.LoadFromHistory(events); err != nil {
		return nil, err
	}

	return f, nil
}

// Exists checks if a friendship exists between two users
// This queries the read model for efficiency
func (r *FriendshipRepository) Exists(ctx context.Context, userID, friendID string) (bool, error) {
	// Note: This queries the read model (projection)
	// In a pure event-sourced system, we'd check the event stream, but that's inefficient
	query := `
		SELECT EXISTS(
			SELECT 1 FROM friendships_read
			WHERE (user_id = $1 AND friend_id = $2)
			   OR (user_id = $2 AND friend_id = $1)
		)
	`
	var exists bool
	err := r.db.QueryRowContext(ctx, query, userID, friendID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}
