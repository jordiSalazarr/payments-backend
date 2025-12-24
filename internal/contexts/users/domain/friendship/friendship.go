package friendship

import (
	"time"

	"payments.jordilaia.app/internal/shared/domain"
)

// Status represents the lifecycle state of a friendship
type Status string

const (
	StatusPending  Status = "pending"
	StatusAccepted Status = "accepted"
	StatusRevoked  Status = "revoked"
)

// Friendship is an aggregate root representing a relationship between two users.
// It uses event sourcing to track state changes and enforce business invariants.
type Friendship struct {
	domain.AggregateRoot

	id        string
	userID    string
	friendID  string
	status    Status
	createdAt time.Time
	updatedAt time.Time
}

// NewFriendship creates a new friendship relationship between two users.
// It validates business rules and records the FriendshipCreated event.
func NewFriendship(id, userID, friendID string) (*Friendship, error) {
	// Validate business rule: cannot befriend yourself
	if userID == friendID {
		return nil, ErrCannotBefriendSelf
	}

	now := time.Now()
	friendship := &Friendship{
		id:        id,
		userID:    userID,
		friendID:  friendID,
		status:    StatusPending,
		createdAt: now,
		updatedAt: now,
	}

	// Set ID in embedded AggregateRoot
	friendship.SetID(id)

	// Record domain event
	event := NewFriendshipCreatedEvent(id, userID, friendID, now)
	friendship.RecordChange(event)

	return friendship, nil
}

// Getters

func (f *Friendship) ID() string {
	return f.id
}

func (f *Friendship) UserID() string {
	return f.userID
}

func (f *Friendship) FriendID() string {
	return f.friendID
}

func (f *Friendship) Status() Status {
	return f.status
}

func (f *Friendship) CreatedAt() time.Time {
	return f.createdAt
}

func (f *Friendship) UpdatedAt() time.Time {
	return f.updatedAt
}

// Status query methods

func (f *Friendship) IsPending() bool {
	return f.status == StatusPending
}

func (f *Friendship) IsAccepted() bool {
	return f.status == StatusAccepted
}

func (f *Friendship) IsRevoked() bool {
	return f.status == StatusRevoked
}

// Domain behavior

// Accept transitions the friendship from pending to accepted state.
// It enforces the business rule that only pending friendships can be accepted.
func (f *Friendship) Accept() error {
	if f.status != StatusPending {
		return ErrCannotAcceptNonPendingFriendship
	}

	now := time.Now()
	f.status = StatusAccepted
	f.updatedAt = now

	// Record domain event
	event := NewFriendshipAcceptedEvent(f.id, f.userID, f.friendID, now)
	f.RecordChange(event)

	return nil
}

// Revoke transitions the friendship from accepted to revoked state.
// It enforces the business rule that only accepted friendships can be revoked.
func (f *Friendship) Revoke() error {
	if f.status != StatusAccepted {
		return ErrCannotRevokeNonAcceptedFriendship
	}

	now := time.Now()
	f.status = StatusRevoked
	f.updatedAt = now

	// Record domain event
	event := NewFriendshipRevokedEvent(f.id, f.userID, f.friendID, now)
	f.RecordChange(event)

	return nil
}

// Apply applies a domain event to rebuild the aggregate state.
// This is used when hydrating the aggregate from the event store.
func (f *Friendship) Apply(event domain.DomainEvent) error {
	switch e := event.(type) {
	case *FriendshipCreatedEvent:
		f.id = e.FriendshipID
		f.userID = e.UserID
		f.friendID = e.FriendID
		f.status = StatusPending
		f.createdAt = e.OccurredAt()
		f.updatedAt = e.OccurredAt()
		f.SetID(e.FriendshipID)

	case *FriendshipAcceptedEvent:
		f.status = StatusAccepted
		f.updatedAt = e.OccurredAt()

	case *FriendshipRevokedEvent:
		f.status = StatusRevoked
		f.updatedAt = e.OccurredAt()

	default:
		return domain.ErrUnknownEvent
	}

	return nil
}

// LoadFromHistory rebuilds the aggregate from a stream of events.
func (f *Friendship) LoadFromHistory(events []domain.DomainEvent) error {
	for _, event := range events {
		if err := f.Apply(event); err != nil {
			return err
		}
	}
	// Clear any recorded changes after loading history
	f.AggregateRoot.ClearChanges()
	return nil
}
