package listfriendships

// Query represents a request to list a user's friendships
type Query struct {
	UserID string
	Limit  *int
	Offset *int
	Status *string // "pending", "accepted", "revoked", or nil for all
}

// NewQuery creates a new ListFriendships query
func NewQuery(userID string, limit, offset *int, status *string) Query {
	return Query{
		UserID: userID,
		Limit:  limit,
		Offset: offset,
		Status: status,
	}
}
