package revokefriendship

// Command represents a request to revoke an accepted friendship
type Command struct {
	FriendshipID string
}

// NewCommand creates a new RevokeFriendship command
func NewCommand(friendshipID string) Command {
	return Command{
		FriendshipID: friendshipID,
	}
}
