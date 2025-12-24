package valueobjects

import (
	"errors"
	"regexp"
	"strings"
)

var (
	// ErrInvalidEmail is returned when trying to create an Email with an invalid format
	ErrInvalidEmail = errors.New("invalid email format")

	// ErrEmptyEmail is returned when trying to create an Email with an empty string
	ErrEmptyEmail = errors.New("email cannot be empty")
)

// Email represents an email address.
// It is a value object - immutable and compared by value, not identity.
// Email addresses are automatically normalized to lowercase.
//
// Example:
//
//	email, err := NewEmail("user@example.com")
//	if err != nil {
//	    return err
//	}
type Email struct {
	value string
}

// emailRegex is a basic regex for email validation (RFC 5322 simplified)
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

// NewEmail creates a new Email value object with validation.
// The email is automatically normalized to lowercase.
func NewEmail(value string) (Email, error) {
	if value == "" {
		return Email{}, ErrEmptyEmail
	}

	// Normalize to lowercase
	normalized := strings.ToLower(strings.TrimSpace(value))

	if !isValidEmail(normalized) {
		return Email{}, ErrInvalidEmail
	}

	return Email{value: normalized}, nil
}

// MustNewEmail creates an Email and panics on error.
// Use this only when you're certain the value is valid (e.g., in tests).
func MustNewEmail(value string) Email {
	email, err := NewEmail(value)
	if err != nil {
		panic(err)
	}
	return email
}

// String returns the email address as a string
func (e Email) String() string {
	return e.value
}

// Value returns the email address as a string (alias for String)
func (e Email) Value() string {
	return e.value
}

// Equals checks if two Email values are equal
func (e Email) Equals(other Email) bool {
	return e.value == other.value
}

// Domain returns the domain part of the email address
func (e Email) Domain() string {
	parts := strings.Split(e.value, "@")
	if len(parts) != 2 {
		return ""
	}
	return parts[1]
}

// LocalPart returns the local part (before @) of the email address
func (e Email) LocalPart() string {
	parts := strings.Split(e.value, "@")
	if len(parts) != 2 {
		return ""
	}
	return parts[0]
}

// isValidEmail validates the email format using a regex pattern
func isValidEmail(email string) bool {
	// Check length constraints
	if len(email) < 3 || len(email) > 254 {
		return false
	}

	// Check format with regex
	return emailRegex.MatchString(email)
}
