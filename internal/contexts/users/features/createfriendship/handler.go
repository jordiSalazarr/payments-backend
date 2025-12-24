package createfriendship

import (
	"context"
	"fmt"

	"payments.jordilaia.app/internal/contexts/users/domain/friendship"
	"payments.jordilaia.app/internal/shared/domain"
	shared "payments.jordilaia.app/internal/shared/infrastructure/eventstore"
)

// Handler handles the CreateFriendship command following CQRS principles.
// It creates a friendship aggregate and persists the events.
type Handler struct {
	eventStore     shared.EventStore
	friendshipRepo friendship.Repository
}

// NewHandler creates a new CreateFriendship handler
func NewHandler(eventStore shared.EventStore, friendshipRepo friendship.Repository) *Handler {
	return &Handler{
		eventStore:     eventStore,
		friendshipRepo: friendshipRepo,
	}
}

// Handle executes the CreateFriendship command.
// Following CQRS principles, it returns only an error (no data).
func (h *Handler) Handle(ctx context.Context, cmd Command) error {
	// 1. Validate command
	if err := h.validate(cmd); err != nil {
		return err
	}

	// 2. Check if friendship already exists
	exists, err := h.friendshipRepo.Exists(ctx, cmd.UserID, cmd.FriendID)
	if err != nil {
		return err
	}
	if exists {
		return ErrFriendshipAlreadyExists
	}

	// 3. Generate friendship ID (deterministic based on user IDs)
	friendshipID := generateFriendshipID(cmd.UserID, cmd.FriendID)

	// 4. Create domain aggregate
	f, err := friendship.NewFriendship(friendshipID, cmd.UserID, cmd.FriendID)
	if err != nil {
		return err
	}

	// 5. Persist events to event store
	streamID := domain.FriendshipStream(friendshipID).String()
	events := f.PullChanges()

	if err := h.eventStore.Append(ctx, streamID, events); err != nil {
		return err
	}

	return nil
}

// validate performs basic input validation
func (h *Handler) validate(cmd Command) error {
	if cmd.UserID == "" {
		return ErrUserIDRequired
	}
	if cmd.FriendID == "" {
		return ErrFriendIDRequired
	}
	return nil
}

// generateFriendshipID creates a deterministic friendship ID from two user IDs.
// The ID is the same regardless of the order of user IDs, ensuring uniqueness.
func generateFriendshipID(userID1, userID2 string) string {
	// Sort IDs to ensure determinism
	if userID1 > userID2 {
		return fmt.Sprintf("friendship-%s-%s", userID2, userID1)
	}
	return fmt.Sprintf("friendship-%s-%s", userID1, userID2)
}
