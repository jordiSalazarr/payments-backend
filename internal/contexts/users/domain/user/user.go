package user

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"payments.jordilaia.app/internal/shared/domain"
	"payments.jordilaia.app/internal/shared/domain/valueobjects"
)

// Domain errors specific to User aggregate
var (
	ErrInvalidName     = errors.New("user name cannot be empty")
	ErrInvalidPassword = errors.New("password cannot be empty")
)

// User is an aggregate root representing a user in the system.
// It embeds domain.AggregateRoot to inherit event sourcing functionality.
type User struct {
	domain.AggregateRoot

	// Private fields with getters for encapsulation
	name      string
	email     valueobjects.Email
	password  string // In production, this should be a Password value object
	createdAt time.Time
	updatedAt time.Time
}

// Factory function with options pattern for creating a new User

// Option is a function that configures a User
type Option func(*User) error

// WithName sets the user's name
func WithName(name string) Option {
	return func(u *User) error {
		if name == "" {
			return ErrInvalidName
		}
		u.name = name
		return nil
	}
}

// WithEmail sets the user's email
func WithEmail(email string) Option {
	return func(u *User) error {
		e, err := valueobjects.NewEmail(email)
		if err != nil {
			return err
		}
		u.email = e
		return nil
	}
}

// WithPassword sets the user's password
func WithPassword(password string) Option {
	return func(u *User) error {
		if password == "" {
			return ErrInvalidPassword
		}
		// In production, hash the password here
		u.password = password
		return nil
	}
}

// NewUser creates a new User aggregate with the given options.
// It automatically records a UserCreated event.
func NewUser(opts ...Option) (*User, error) {
	now := time.Now()
	userID := uuid.NewString()

	user := &User{
		createdAt: now,
		updatedAt: now,
	}

	// Set the ID in the embedded AggregateRoot
	user.SetID(userID)

	// Apply all options
	for _, opt := range opts {
		if err := opt(user); err != nil {
			return nil, err
		}
	}

	// Validate required fields
	if user.name == "" {
		return nil, ErrInvalidName
	}
	if user.email.String() == "" {
		return nil, valueobjects.ErrEmptyEmail
	}
	if user.password == "" {
		return nil, ErrInvalidPassword
	}

	// Record the UserCreated event
	event := NewUserCreated(
		userID,
		user.name,
		user.email.String(),
		user.password,
		now,
	)

	user.RecordChange(event)

	return user, nil
}

// Getters for encapsulated fields

// ID returns the user's unique identifier
func (u *User) ID() string {
	return u.GetID()
}

// Name returns the user's name
func (u *User) Name() string {
	return u.name
}

// Email returns the user's email
func (u *User) Email() valueobjects.Email {
	return u.email
}

// CreatedAt returns when the user was created
func (u *User) CreatedAt() time.Time {
	return u.createdAt
}

// UpdatedAt returns when the user was last updated
func (u *User) UpdatedAt() time.Time {
	return u.updatedAt
}

// Domain behavior methods

// ChangePassword changes the user's password
func (u *User) ChangePassword(newPassword string) error {
	if newPassword == "" {
		return ErrInvalidPassword
	}

	// In production, hash the password here
	u.password = newPassword
	u.updatedAt = time.Now()

	// Record the event
	event := NewUserPasswordChanged(u.GetID(), u.updatedAt)
	u.RecordChange(event)

	return nil
}

// Apply applies a domain event to rebuild the aggregate state.
// This is used when hydrating the aggregate from the event store.
func (u *User) Apply(event domain.DomainEvent) error {
	switch e := event.(type) {
	case UserCreated:
		u.SetID(e.AggregateID())
		u.name = e.Name
		u.email, _ = valueobjects.NewEmail(e.Email)
		u.password = e.Password
		u.createdAt = e.CreatedAt
		return nil

	case UserPasswordChanged:
		u.updatedAt = e.ChangedAt
		return nil

	default:
		return domain.ErrUnknownEvent
	}
}

// LoadFromHistory rebuilds the aggregate from a stream of events.
// This method uses the embedded AggregateRoot's LoadFromHistory.
func (u *User) LoadFromHistory(events []domain.DomainEvent) error {
	return u.AggregateRoot.LoadFromHistory(events, u.Apply)
}
