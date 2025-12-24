package upcasting

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
)

// Upcaster transforms an event payload from one version to the next.
// Implementations should be deterministic and side-effect free.
type Upcaster interface {
	EventName() string
	FromVersion() int
	ToVersion() int
	Upcast(raw json.RawMessage) (json.RawMessage, error)
}

// Registry keeps track of the latest event versions and the upcasters
// required to reach that version.
type Registry struct {
	mu        sync.RWMutex
	latest    map[string]int
	upcasters map[string]map[int]Upcaster // event name -> fromVersion -> upcaster
}

// NewRegistry creates an empty upcaster registry.
func NewRegistry() *Registry {
	return &Registry{
		latest:    make(map[string]int),
		upcasters: make(map[string]map[int]Upcaster),
	}
}

// RegisterLatest sets the latest known version for an event name.
// This should be called once per event name during initialization.
func (r *Registry) RegisterLatest(eventName string, version int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if version <= 0 {
		return
	}
	r.latest[eventName] = version
}

// LatestVersion returns the latest registered version for an event name.
func (r *Registry) LatestVersion(eventName string) (int, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.latest[eventName]
	return v, ok
}

// RegisterUpcaster registers an upcaster for a specific event and starting version.
func (r *Registry) RegisterUpcaster(u Upcaster) error {
	if u == nil {
		return errors.New("upcaster is nil")
	}
	if u.EventName() == "" {
		return errors.New("upcaster event name is empty")
	}
	if u.FromVersion() <= 0 || u.ToVersion() <= 0 {
		return fmt.Errorf("invalid upcaster versions for %s: from=%d to=%d", u.EventName(), u.FromVersion(), u.ToVersion())
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.upcasters[u.EventName()]; !ok {
		r.upcasters[u.EventName()] = make(map[int]Upcaster)
	}
	r.upcasters[u.EventName()][u.FromVersion()] = u
	return nil
}

// Upcast walks the upcaster chain from fromVersion until the latest version is reached.
// It returns the transformed payload, the final version, or an error if the chain is incomplete.
func (r *Registry) Upcast(eventName string, fromVersion int, payload json.RawMessage) (json.RawMessage, int, error) {
	r.mu.RLock()
	targetVersion, ok := r.latest[eventName]
	r.mu.RUnlock()
	if !ok || targetVersion <= fromVersion {
		// Nothing to do or no information about the event.
		return payload, fromVersion, nil
	}

	currentVersion := fromVersion
	currentPayload := payload

	for currentVersion < targetVersion {
		r.mu.RLock()
		upcastersByVersion := r.upcasters[eventName]
		r.mu.RUnlock()

		if upcastersByVersion == nil {
			return payload, fromVersion, fmt.Errorf("no upcasters registered for event %s", eventName)
		}

		upcaster, ok := upcastersByVersion[currentVersion]
		if !ok {
			return payload, fromVersion, fmt.Errorf("missing upcaster for %s from version %d", eventName, currentVersion)
		}

		nextPayload, err := upcaster.Upcast(currentPayload)
		if err != nil {
			return payload, fromVersion, fmt.Errorf("upcasting %s from v%d to v%d: %w", eventName, upcaster.FromVersion(), upcaster.ToVersion(), err)
		}

		currentPayload = nextPayload
		currentVersion = upcaster.ToVersion()

		if currentVersion <= upcaster.FromVersion() {
			return payload, fromVersion, fmt.Errorf("upcaster for %s did not advance version (from %d to %d)", eventName, upcaster.FromVersion(), upcaster.ToVersion())
		}
	}

	return currentPayload, currentVersion, nil
}
