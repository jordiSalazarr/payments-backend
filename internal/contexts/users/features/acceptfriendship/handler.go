package acceptfriendship

import (
	"context"

	"payments.jordilaia.app/internal/contexts/users/domain/friendship"
	"payments.jordilaia.app/internal/shared/domain"
	shared "payments.jordilaia.app/internal/shared/infrastructure/eventstore"
)

// Handler handles the AcceptFriendship command.
// It loads the friendship aggregate, executes domain logic, and persists events.
type Handler struct {
	eventStore     shared.EventStore
	friendshipRepo friendship.Repository
}

// NewHandler creates a new AcceptFriendship handler
func NewHandler(eventStore shared.EventStore, friendshipRepo friendship.Repository) *Handler {
	return &Handler{
		eventStore:     eventStore,
		friendshipRepo: friendshipRepo,
	}
}

// Handle executes the AcceptFriendship command.
// Following event sourcing patterns, it:
// 1. Loads the aggregate from event history
// 2. Executes domain logic
// 3. Persists new events
func (h *Handler) Handle(ctx context.Context, cmd Command) error {
	// 1. Validate command
	if cmd.FriendshipID == "" {
		return ErrFriendshipIDRequired
	}

	// 2. Load friendship aggregate from event store
	f, err := h.friendshipRepo.Load(ctx, cmd.FriendshipID)
	if err != nil {
		return err
	}

	// 3. Execute domain behavior (enforces business rules)
	if err := f.Accept(); err != nil {
		return err
	}

	// 4. Persist new events
	streamID := domain.FriendshipStream(cmd.FriendshipID).String()
	events := f.PullChanges()

	if err := h.eventStore.Append(ctx, streamID, events); err != nil {
		return err
	}

	return nil
}
