package inmemory

import (
	"context"
	"errors"
	"sync"

	"payments.jordilaia.app/internal/events/types"
)

var ErrConcurrencyConflict = errors.New("concurrency conflict: expected version does not match")

type InMemoryEventStore struct {
	mu      sync.Mutex
	Streams map[string][]types.Event
}

func NewInMemoryEventStore() *InMemoryEventStore {
	return &InMemoryEventStore{
		Streams: map[string][]types.Event{},
	}
}

func (s *InMemoryEventStore) Append(ctx context.Context, streamID string, events []types.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range events {
		_ = e
		s.Streams[streamID] = append(s.Streams[streamID], e)
	}
	return nil
}

func (s *InMemoryEventStore) Load(streamID string) []types.Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	cpy := make([]types.Event, len(s.Streams[streamID]))
	copy(cpy, s.Streams[streamID])
	return cpy
}

func (s *InMemoryEventStore) EventsForKey(key string) []types.Event {
	return s.Streams[key]
}
