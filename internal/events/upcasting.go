package domainevents

import (
	"encoding/json"

	"payments.jordilaia.app/internal/shared/infrastructure/upcasting"
)

var defaultUpcasterRegistry = upcasting.NewRegistry()

// RegisterEventVersion records the latest known version for an event name.
func RegisterEventVersion(eventName string, version int) {
	defaultUpcasterRegistry.RegisterLatest(eventName, version)
}

// LatestEventVersion returns the latest registered version for the given event name.
func LatestEventVersion(eventName string) int {
	if v, ok := defaultUpcasterRegistry.LatestVersion(eventName); ok {
		return v
	}
	return 0
}

// RegisterUpcaster registers an upcaster for an event.
func RegisterUpcaster(u upcasting.Upcaster) error {
	return defaultUpcasterRegistry.RegisterUpcaster(u)
}

// UpcastRaw applies registered upcasters to the payload until it reaches the latest version.
func UpcastRaw(eventName string, fromVersion int, payload []byte) ([]byte, int, error) {
	out, version, err := defaultUpcasterRegistry.Upcast(eventName, fromVersion, json.RawMessage(payload))
	return []byte(out), version, err
}
