package domain

import "errors"

// Common domain errors that can occur across all aggregates

var (
	// ErrUnknownEvent is returned when an aggregate receives an event it doesn't recognize
	ErrUnknownEvent = errors.New("unknown event type")

	// ErrInvalidAggregateID is returned when an aggregate ID is empty or invalid
	ErrInvalidAggregateID = errors.New("invalid aggregate ID")

	// ErrAggregateNotFound is returned when an aggregate cannot be found
	ErrAggregateNotFound = errors.New("aggregate not found")

	// ErrConcurrencyConflict is returned when there's a version mismatch during save
	ErrConcurrencyConflict = errors.New("concurrency conflict: aggregate version mismatch")
)
