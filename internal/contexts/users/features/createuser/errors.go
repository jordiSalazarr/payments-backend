package createuser

import "errors"

var (
	// ErrNameRequired is returned when the name field is empty
	ErrNameRequired = errors.New("name is required")

	// ErrEmailRequired is returned when the email field is empty
	ErrEmailRequired = errors.New("email is required")

	// ErrPasswordRequired is returned when the password field is empty
	ErrPasswordRequired = errors.New("password is required")
)
