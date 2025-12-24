package persistence

import (
	"context"
	"database/sql"

	"payments.jordilaia.app/internal/contexts/users/domain/user"
	"payments.jordilaia.app/internal/shared/domain"
	shared "payments.jordilaia.app/internal/shared/infrastructure/eventstore"
)

// UserRepository is the event-sourced repository for User aggregates.
// It implements the user.Repository interface (hexagonal architecture port).
type UserRepository struct {
	eventStore shared.EventStore
	db         *sql.DB
}

// NewUserRepository creates a new event-sourced User repository
func NewUserRepository(eventStore shared.EventStore, db *sql.DB) *UserRepository {
	return &UserRepository{
		eventStore: eventStore,
		db:         db,
	}
}

// Save persists a User aggregate by appending its uncommitted events to the event store
func (r *UserRepository) Save(ctx context.Context, u *user.User) error {
	// Get uncommitted events from aggregate
	domainEvents := u.PullChanges()
	if len(domainEvents) == 0 {
		return nil // Nothing to save
	}

	// Convert domain.DomainEvent to types.Event (for compatibility with existing event store)
	// Append events to stream
	streamID := domain.UserStream(u.ID()).String()
	return r.eventStore.Append(ctx, streamID, domainEvents)
}

// Load reconstructs a User aggregate from its event stream
func (r *UserRepository) Load(ctx context.Context, userID string) (*user.User, error) {
	// Load events from stream
	streamID := domain.UserStream(userID).String()
	events, err := r.eventStore.Load(ctx, streamID)
	if err != nil {
		return nil, err
	}

	if len(events) == 0 {
		return nil, user.ErrUserNotFound
	}

	// Reconstruct aggregate from history
	u := &user.User{}
	if err := u.LoadFromHistory(events); err != nil {
		return nil, err
	}

	return u, nil
}

// ExistsByEmail checks if a user with the given email already exists
// This checks the unique_mails table (write model constraint)
func (r *UserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM unique_mails WHERE mail = $1)"
	err := r.db.QueryRowContext(ctx, query, email).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

// RegisterUniqueEmail registers an email as unique (for write model constraint)
// This is called during user creation to ensure email uniqueness
func (r *UserRepository) RegisterUniqueEmail(ctx context.Context, email string) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO unique_mails (mail) VALUES ($1)", email)
	return err
}
