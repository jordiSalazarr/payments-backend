package domainevents

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"payments.jordilaia.app/internal/events/types"
	// NOTE: This file is deprecated and only used by old command handlers
	// that will be deleted. The new refactored architecture doesn't use this registry.
)

type EventPublisher interface {
	Publish(e types.Event) error
}

type EventsRepository interface {
	Append(ctx context.Context, streamID string, events []types.Event) error
	AppendNewStream(ctx context.Context, streamID string, events []types.Event) error
	Load(ctx context.Context, streamID string) []types.Event
}

var (
	mu       sync.RWMutex
	registry = map[string]func() types.Event{}
)

// Register permite extender el factory desde otros paquetes (útil en tests o módulos adicionales).
func Register(name string, ctor func() types.Event) {
	mu.Lock()
	registry[name] = ctor
	mu.Unlock()
}

// Unmarshal convierte name + JSON bytes en un Event concreto.
func Unmarshal(name string, data []byte) (types.Event, error) {
	mu.RLock()
	ctor, ok := registry[name]
	mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("unknown event name: %s", name)
	}
	ev := ctor()
	if err := json.Unmarshal(data, ev); err != nil {
		return nil, fmt.Errorf("unmarshal %s: %w", name, err)
	}
	return ev, nil
}

// helpers de conveniencia
func MustUnmarshal(name string, data []byte) types.Event {
	ev, err := Unmarshal(name, data)
	if err != nil {
		panic(err)
	}
	return ev
}
