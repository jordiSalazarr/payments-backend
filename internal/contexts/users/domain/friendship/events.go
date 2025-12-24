package friendship

import (
	"encoding/json"
	"time"

	"payments.jordilaia.app/internal/shared/domain"
)

// Event names and versions
const (
	FriendshipCreatedEventName    = "friendship.created"
	FriendshipCreatedEventVersion = 1

	FriendshipAcceptedEventName    = "friendship.accepted"
	FriendshipAcceptedEventVersion = 1

	FriendshipRevokedEventName    = "friendship.removed"
	FriendshipRevokedEventVersion = 1
)

// FriendshipCreatedEvent is emitted when a new friendship request is created
type FriendshipCreatedEvent struct {
	domain.BaseEvent
	FriendshipID string
	UserID       string
	FriendID     string
}

// FriendshipAcceptedEvent is emitted when a friendship request is accepted
type FriendshipAcceptedEvent struct {
	domain.BaseEvent
	FriendshipID string
	UserID       string
	FriendID     string
}

// FriendshipRevokedEvent is emitted when an accepted friendship is revoked
type FriendshipRevokedEvent struct {
	domain.BaseEvent
	FriendshipID string
	UserID       string
	FriendID     string
}

// NewFriendshipCreatedEvent creates a new FriendshipCreated event
func NewFriendshipCreatedEvent(friendshipID, userID, friendID string, occurredAt time.Time) *FriendshipCreatedEvent {
	return &FriendshipCreatedEvent{
		BaseEvent: domain.NewBaseEvent(
			FriendshipCreatedEventName,
			"friendship",
			friendshipID,
			FriendshipCreatedEventVersion,
		),
		FriendshipID: friendshipID,
		UserID:       userID,
		FriendID:     friendID,
	}
}

// NewFriendshipAcceptedEvent creates a new FriendshipAccepted event
func NewFriendshipAcceptedEvent(friendshipID, userID, friendID string, occurredAt time.Time) *FriendshipAcceptedEvent {
	return &FriendshipAcceptedEvent{
		BaseEvent: domain.NewBaseEvent(
			FriendshipAcceptedEventName,
			"friendship",
			friendshipID,
			FriendshipAcceptedEventVersion,
		),
		FriendshipID: friendshipID,
		UserID:       userID,
		FriendID:     friendID,
	}
}

// NewFriendshipRevokedEvent creates a new FriendshipRevoked event
func NewFriendshipRevokedEvent(friendshipID, userID, friendID string, occurredAt time.Time) *FriendshipRevokedEvent {
	return &FriendshipRevokedEvent{
		BaseEvent: domain.NewBaseEvent(
			FriendshipRevokedEventName,
			"friendship",
			friendshipID,
			FriendshipRevokedEventVersion,
		),
		FriendshipID: friendshipID,
		UserID:       userID,
		FriendID:     friendID,
	}
}

// EventData implementations for serialization

func (e *FriendshipCreatedEvent) EventData() []byte {
	data, _ := json.Marshal(map[string]interface{}{
		"friendship_id": e.FriendshipID,
		"user_id":       e.UserID,
		"friend_id":     e.FriendID,
	})
	return data
}

func (e *FriendshipAcceptedEvent) EventData() []byte {
	data, _ := json.Marshal(map[string]interface{}{
		"friendship_id": e.FriendshipID,
		"user_id":       e.UserID,
		"friend_id":     e.FriendID,
	})
	return data
}

func (e *FriendshipRevokedEvent) EventData() []byte {
	data, _ := json.Marshal(map[string]interface{}{
		"friendship_id": e.FriendshipID,
		"user_id":       e.UserID,
		"friend_id":     e.FriendID,
	})
	return data
}
