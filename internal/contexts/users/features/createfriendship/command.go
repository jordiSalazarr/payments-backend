package createfriendship

// Command represents a request to create a new friendship
type Command struct {
	UserID   string
	FriendID string
}

// NewCommand creates a new CreateFriendship command
func NewCommand(userID, friendID string) Command {
	return Command{
		UserID:   userID,
		FriendID: friendID,
	}
}
