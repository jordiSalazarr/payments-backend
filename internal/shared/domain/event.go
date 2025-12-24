package domain

import (
	"time"

	"github.com/google/uuid"
)

// DomainEvent represents a domain event that occurred in the system.
// All domain events must implement this interface.
type DomainEvent interface {
	// EventID returns the unique identifier for this event instance
	EventID() uuid.UUID

	// EventName returns the name of the event (e.g., "user.created")
	EventName() string

	// EventVersion returns the schema version of this event for upcasting
	EventVersion() int

	// AggregateID returns the ID of the aggregate that produced this event
	AggregateID() string

	// AggregateType returns the type of the aggregate (e.g., "user", "wallet")
	AggregateType() string

	// OccurredAt returns when the event occurred
	OccurredAt() time.Time
}

// BaseEvent provides a default implementation of DomainEvent.
// Concrete events should embed this struct.
type BaseEvent struct {
	id            uuid.UUID
	name          string
	version       int
	aggregateID   string
	aggregateType string
	occurredAt    time.Time
}

// NewBaseEvent creates a new BaseEvent with the provided metadata.
func NewBaseEvent(name, aggregateType, aggregateID string, version int) BaseEvent {
	return BaseEvent{
		id:            uuid.New(),
		name:          name,
		version:       version,
		aggregateID:   aggregateID,
		aggregateType: aggregateType,
		occurredAt:    time.Now(),
	}
}

// EventID returns the unique identifier for this event instance
func (e BaseEvent) EventID() uuid.UUID {
	return e.id
}

// EventName returns the name of the event
func (e BaseEvent) EventName() string {
	return e.name
}

// EventVersion returns the schema version of this event
func (e BaseEvent) EventVersion() int {
	return e.version
}

// AggregateID returns the ID of the aggregate that produced this event
func (e BaseEvent) AggregateID() string {
	return e.aggregateID
}

// AggregateType returns the type of the aggregate
func (e BaseEvent) AggregateType() string {
	return e.aggregateType
}

// OccurredAt returns when the event occurred
func (e BaseEvent) OccurredAt() time.Time {
	return e.occurredAt
}
