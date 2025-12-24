package userreadmodel

import (
	"context"
	"database/sql"

	"payments.jordilaia.app/internal/contexts/users/domain/user"
	"payments.jordilaia.app/internal/shared/domain"
)

// Projector projects User domain events into the users_read table (read model).
// It implements the event handler pattern for CQRS read model updates.
type Projector struct {
	db *sql.DB
}

// NewProjector creates a new User read model projector
func NewProjector(db *sql.DB) *Projector {
	return &Projector{db: db}
}

// Handle processes a domain event and updates the read model accordingly
func (p *Projector) Handle(ctx context.Context, event domain.DomainEvent) error {
	switch e := event.(type) {
	case *user.UserCreated:
		return p.onUserCreated(ctx, e)
	case user.UserCreated: // Handle both pointer and value
		return p.onUserCreated(ctx, &e)
	case *user.UserPasswordChanged:
		return p.onUserPasswordChanged(ctx, e)
	case user.UserPasswordChanged:
		return p.onUserPasswordChanged(ctx, &e)
	default:
		// Ignore events we don't handle
		return nil
	}
}

// onUserCreated handles the UserCreated event by inserting into users_read table
func (p *Projector) onUserCreated(ctx context.Context, e *user.UserCreated) error {
	query := `
		INSERT INTO users_read (id, name, mail, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO NOTHING
	`
	_, err := p.db.ExecContext(
		ctx,
		query,
		e.AggregateID(),
		e.Name,
		e.Email,
		e.OccurredAt(),
		e.OccurredAt(),
	)
	return err
}

// onUserPasswordChanged handles the UserPasswordChanged event
func (p *Projector) onUserPasswordChanged(ctx context.Context, e *user.UserPasswordChanged) error {
	query := `
		UPDATE users_read
		SET updated_at = $1
		WHERE id = $2
	`
	_, err := p.db.ExecContext(
		ctx,
		query,
		e.OccurredAt(),
		e.AggregateID(),
	)
	return err
}

// SubscribedEvents returns the list of event names this projector handles
func (p *Projector) SubscribedEvents() []string {
	return []string{
		user.UserCreatedEventName,
		user.UserPasswordChangedEventName,
	}
}

// OnUserCreated is the exported version of onUserCreated for external registration
func (p *Projector) OnUserCreated(ctx context.Context, e interface{}) error {
	switch event := e.(type) {
	case *user.UserCreated:
		return p.onUserCreated(ctx, event)
	case user.UserCreated:
		return p.onUserCreated(ctx, &event)
	default:
		// Try to handle as domain event
		if de, ok := e.(domain.DomainEvent); ok {
			return p.Handle(ctx, de)
		}
		return nil
	}
}

// OnUserPasswordChanged is the exported version of onUserPasswordChanged
func (p *Projector) OnUserPasswordChanged(ctx context.Context, e interface{}) error {
	switch event := e.(type) {
	case *user.UserPasswordChanged:
		return p.onUserPasswordChanged(ctx, event)
	case user.UserPasswordChanged:
		return p.onUserPasswordChanged(ctx, &event)
	default:
		if de, ok := e.(domain.DomainEvent); ok {
			return p.Handle(ctx, de)
		}
		return nil
	}
}
