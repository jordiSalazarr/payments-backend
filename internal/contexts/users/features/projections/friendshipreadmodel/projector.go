package friendshipreadmodel

import (
	"context"
	"database/sql"

	"payments.jordilaia.app/internal/contexts/users/domain/friendship"
	"payments.jordilaia.app/internal/shared/domain"
)

// Projector projects Friendship domain events into the friendships_read table (read model)
type Projector struct {
	db *sql.DB
}

// NewProjector creates a new Friendship read model projector
func NewProjector(db *sql.DB) *Projector {
	return &Projector{db: db}
}

// Handle processes a domain event and updates the read model accordingly
func (p *Projector) Handle(ctx context.Context, event domain.DomainEvent) error {
	switch e := event.(type) {
	case *friendship.FriendshipCreatedEvent:
		return p.onFriendshipCreated(ctx, e)
	case friendship.FriendshipCreatedEvent:
		return p.onFriendshipCreated(ctx, &e)
	case *friendship.FriendshipAcceptedEvent:
		return p.onFriendshipAccepted(ctx, e)
	case friendship.FriendshipAcceptedEvent:
		return p.onFriendshipAccepted(ctx, &e)
	case *friendship.FriendshipRevokedEvent:
		return p.onFriendshipRevoked(ctx, e)
	case friendship.FriendshipRevokedEvent:
		return p.onFriendshipRevoked(ctx, &e)
	default:
		// Ignore events we don't handle
		return nil
	}
}

// onFriendshipCreated handles the FriendshipCreated event
func (p *Projector) onFriendshipCreated(ctx context.Context, e *friendship.FriendshipCreatedEvent) error {
	query := `
		INSERT INTO friendships_read (id, user_id, friend_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO NOTHING
	`
	_, err := p.db.ExecContext(
		ctx,
		query,
		e.FriendshipID,
		e.UserID,
		e.FriendID,
		"pending",
		e.OccurredAt(),
		e.OccurredAt(),
	)
	return err
}

// onFriendshipAccepted handles the FriendshipAccepted event
func (p *Projector) onFriendshipAccepted(ctx context.Context, e *friendship.FriendshipAcceptedEvent) error {
	query := `
		UPDATE friendships_read
		SET status = $1, updated_at = $2
		WHERE id = $3
	`
	_, err := p.db.ExecContext(
		ctx,
		query,
		"accepted",
		e.OccurredAt(),
		e.FriendshipID,
	)
	return err
}

// onFriendshipRevoked handles the FriendshipRevoked event
func (p *Projector) onFriendshipRevoked(ctx context.Context, e *friendship.FriendshipRevokedEvent) error {
	query := `
		UPDATE friendships_read
		SET status = $1, updated_at = $2
		WHERE id = $3
	`
	_, err := p.db.ExecContext(
		ctx,
		query,
		"revoked",
		e.OccurredAt(),
		e.FriendshipID,
	)
	return err
}

// OnFriendshipCreated is the exported version for external registration
func (p *Projector) OnFriendshipCreated(ctx context.Context, e interface{}) error {
	switch event := e.(type) {
	case *friendship.FriendshipCreatedEvent:
		return p.onFriendshipCreated(ctx, event)
	case friendship.FriendshipCreatedEvent:
		return p.onFriendshipCreated(ctx, &event)
	default:
		if de, ok := e.(domain.DomainEvent); ok {
			return p.Handle(ctx, de)
		}
		return nil
	}
}

// OnFriendshipAccepted is the exported version for external registration
func (p *Projector) OnFriendshipAccepted(ctx context.Context, e interface{}) error {
	switch event := e.(type) {
	case *friendship.FriendshipAcceptedEvent:
		return p.onFriendshipAccepted(ctx, event)
	case friendship.FriendshipAcceptedEvent:
		return p.onFriendshipAccepted(ctx, &event)
	default:
		if de, ok := e.(domain.DomainEvent); ok {
			return p.Handle(ctx, de)
		}
		return nil
	}
}

// OnFriendshipRevoked is the exported version for external registration
func (p *Projector) OnFriendshipRevoked(ctx context.Context, e interface{}) error {
	switch event := e.(type) {
	case *friendship.FriendshipRevokedEvent:
		return p.onFriendshipRevoked(ctx, event)
	case friendship.FriendshipRevokedEvent:
		return p.onFriendshipRevoked(ctx, &event)
	default:
		if de, ok := e.(domain.DomainEvent); ok {
			return p.Handle(ctx, de)
		}
		return nil
	}
}

// SubscribedEvents returns the list of event names this projector handles
func (p *Projector) SubscribedEvents() []string {
	return []string{
		friendship.FriendshipCreatedEventName,
		friendship.FriendshipAcceptedEventName,
		friendship.FriendshipRevokedEventName,
	}
}
