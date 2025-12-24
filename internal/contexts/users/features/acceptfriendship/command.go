package acceptfriendship

// Command represents a request to accept a pending friendship
type Command struct {
	FriendshipID string
}

// NewCommand creates a new AcceptFriendship command
func NewCommand(friendshipID string) Command {
	return Command{
		FriendshipID: friendshipID,
	}
}
