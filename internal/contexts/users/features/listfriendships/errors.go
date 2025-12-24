package listfriendships

import "errors"

var (
	// ErrUserIDRequired is returned when the UserID field is empty
	ErrUserIDRequired = errors.New("user ID is required")
)
