package domain

type AggregateRoot struct {
	id      string
	version int
	changes []DomainEvent
}

// GetID returns the aggregate's unique identifier
func (a *AggregateRoot) GetID() string {
	return a.id
}

// SetID sets the aggregate's unique identifier.
// This should only be called during aggregate creation.
func (a *AggregateRoot) SetID(id string) {
	a.id = id
}

// GetVersion returns the current version of the aggregate.
// The version increments with each recorded event.
func (a *AggregateRoot) GetVersion() int {
	return a.version
}

// GetChanges returns all uncommitted events.
// This is used for inspecting events without removing them.
func (a *AggregateRoot) GetChanges() []DomainEvent {
	return a.changes
}

// PullChanges returns all uncommitted events and clears the internal list.
// This is called when persisting events to the event store.
func (a *AggregateRoot) PullChanges() []DomainEvent {
	changes := a.changes
	a.changes = nil
	return changes
}

// RecordChange adds a new event to the list of uncommitted changes.
// This should be called by aggregate methods when state changes occur.
func (a *AggregateRoot) RecordChange(event DomainEvent) {
	a.changes = append(a.changes, event)
	a.version++
}

// ClearChanges removes all uncommitted events.
// This is primarily used for testing.
func (a *AggregateRoot) ClearChanges() {
	a.changes = nil
}

// LoadFromHistory rebuilds the aggregate state from a stream of events.
// The concrete aggregate must implement the Apply method to handle each event type.
//
// This method is called when hydrating an aggregate from the event store.
func (a *AggregateRoot) LoadFromHistory(events []DomainEvent, applyFunc func(DomainEvent) error) error {
	for _, event := range events {
		if err := applyFunc(event); err != nil {
			return err
		}
		a.version++
	}
	// Clear any changes that might have been recorded during Apply
	a.changes = nil
	return nil
}
