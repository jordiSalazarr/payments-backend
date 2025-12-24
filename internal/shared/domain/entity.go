package domain

// Entity represents a domain object with a unique identity.
// Unlike value objects, entities are distinguished by their ID, not their attributes.

// Entities can be mutable and their attributes can change over time,
// but their identity remains constant.
type Entity interface {
	// GetID returns the unique identifier of the entity
	GetID() string
}

// BaseEntity provides a basic implementation of Entity.
// Domain entities can embed this if they don't need aggregate functionality.
type BaseEntity struct {
	id string
}

// NewBaseEntity creates a new BaseEntity with the given ID
func NewBaseEntity(id string) BaseEntity {
	return BaseEntity{id: id}
}

// GetID returns the entity's unique identifier
func (e BaseEntity) GetID() string {
	return e.id
}

// SetID sets the entity's unique identifier
func (e *BaseEntity) SetID(id string) {
	e.id = id
}
