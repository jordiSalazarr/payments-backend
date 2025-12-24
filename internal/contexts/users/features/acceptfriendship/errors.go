package acceptfriendship

import "errors"

var (
	// ErrFriendshipIDRequired is returned when the FriendshipID field is empty
	ErrFriendshipIDRequired = errors.New("friendship ID is required")
)
