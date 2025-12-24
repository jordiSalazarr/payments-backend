package types

import (
	"time"

	"github.com/google/uuid"
)

type Event interface {
	EventName() string
	OccurredAt() time.Time

	EventID() uuid.UUID
	EventData() []byte
	EventVersion() int
}
