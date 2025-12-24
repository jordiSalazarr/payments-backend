package listfriendships

import "context"

// Handler handles the ListFriendships query
type Handler struct {
	readRepo ReadRepository
}

// NewHandler creates a new ListFriendships handler
func NewHandler(readRepo ReadRepository) *Handler {
	return &Handler{
		readRepo: readRepo,
	}
}

// Handle executes the ListFriendships query
func (h *Handler) Handle(ctx context.Context, query Query) ([]*FriendshipDTO, error) {
	if query.UserID == "" {
		return nil, ErrUserIDRequired
	}

	filter := &Filter{
		Limit:  query.Limit,
		Offset: query.Offset,
		Status: query.Status,
	}

	return h.readRepo.ListByUserID(ctx, query.UserID, filter)
}
