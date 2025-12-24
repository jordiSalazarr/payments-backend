package friendship

import "errors"

var (
	// ErrCannotBefriendSelf is returned when attempting to create a friendship with oneself
	ErrCannotBefriendSelf = errors.New("cannot befriend yourself")

	// ErrCannotAcceptNonPendingFriendship is returned when attempting to accept a friendship that is not pending
	ErrCannotAcceptNonPendingFriendship = errors.New("can only accept pending friendships")

	// ErrCannotRevokeNonAcceptedFriendship is returned when attempting to revoke a friendship that is not accepted
	ErrCannotRevokeNonAcceptedFriendship = errors.New("can only revoke accepted friendships")

	// ErrFriendshipNotFound is returned when a friendship cannot be found
	ErrFriendshipNotFound = errors.New("friendship not found")
)
