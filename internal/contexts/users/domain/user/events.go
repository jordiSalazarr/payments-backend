package user

import (
	"time"

	"payments.jordilaia.app/internal/shared/domain"
)

// Event names and versions
const (
	UserCreatedEventName    = "user.created"
	UserCreatedEventVersion = 1

	UserPasswordChangedEventName    = "user.password_changed"
	UserPasswordChangedEventVersion = 1
)

// UserCreated is a domain event that occurs when a new user is created.
// It embeds domain.BaseEvent to inherit common event functionality.
type UserCreated struct {
	domain.BaseEvent

	// Event-specific fields
	Name     string
	Email    string
	Password string
	CreatedAt time.Time
}

// NewUserCreated creates a new UserCreated event
func NewUserCreated(userID, name, email, password string, createdAt time.Time) UserCreated {
	return UserCreated{
		BaseEvent: domain.NewBaseEvent(
			UserCreatedEventName,
			"user",
			userID,
			UserCreatedEventVersion,
		),
		Name:      name,
		Email:     email,
		Password:  password,
		CreatedAt: createdAt,
	}
}

// UserPasswordChanged is a domain event that occurs when a user changes their password.
type UserPasswordChanged struct {
	domain.BaseEvent

	ChangedAt time.Time
}

// NewUserPasswordChanged creates a new UserPasswordChanged event
func NewUserPasswordChanged(userID string, changedAt time.Time) UserPasswordChanged {
	return UserPasswordChanged{
		BaseEvent: domain.NewBaseEvent(
			UserPasswordChangedEventName,
			"user",
			userID,
			UserPasswordChangedEventVersion,
		),
		ChangedAt: changedAt,
	}
}
