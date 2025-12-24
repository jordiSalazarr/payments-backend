package getuser

import "errors"

var (
	// ErrEmailRequired is returned when the email field is empty
	ErrEmailRequired = errors.New("email is required")

	// ErrUserNotFound is returned when a user cannot be found
	ErrUserNotFound = errors.New("user not found")
)
