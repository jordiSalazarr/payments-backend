package createfriendship

import "errors"

var (
	// ErrUserIDRequired is returned when the UserID field is empty
	ErrUserIDRequired = errors.New("user ID is required")

	// ErrFriendIDRequired is returned when the FriendID field is empty
	ErrFriendIDRequired = errors.New("friend ID is required")

	// ErrFriendshipAlreadyExists is returned when a friendship already exists between two users
	ErrFriendshipAlreadyExists = errors.New("friendship already exists")
)
