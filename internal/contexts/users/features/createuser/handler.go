package createuser

import (
	"context"

	"payments.jordilaia.app/internal/contexts/users/domain/user"
	"payments.jordilaia.app/internal/shared/domain"
	shared "payments.jordilaia.app/internal/shared/infrastructure/eventstore"
)

// Handler handles the CreateUser command following CQRS principles.
// It orchestrates the use case: validate, create domain aggregate, persist events.
type Handler struct {
	eventStore shared.EventStore
	userRepo   user.Repository
}

// NewHandler creates a new CreateUser handler
func NewHandler(eventStore shared.EventStore, userRepo user.Repository) *Handler {
	return &Handler{
		eventStore: eventStore,
		userRepo:   userRepo,
	}
}

// Handle executes the CreateUser command.
// Following CQRS principles, it returns only an error (no data).
// Clients should query the read model separately if they need the created user data.
func (h *Handler) Handle(ctx context.Context, cmd Command) error {
	// 1. Validate command
	if err := h.validate(cmd); err != nil {
		return err
	}

	// 2. Check email uniqueness (business rule)
	exists, err := h.userRepo.ExistsByEmail(ctx, cmd.Email)
	if err != nil {
		return err
	}
	if exists {
		return user.ErrEmailAlreadyExists
	}

	// 3. Create domain aggregate using options pattern
	u, err := user.NewUser(
		user.WithName(cmd.Name),
		user.WithEmail(cmd.Email),
		user.WithPassword(cmd.Password),
	)
	if err != nil {
		return err
	}

	// 4. Persist events to event store
	streamID := domain.UserStream(u.ID()).String()
	events := u.PullChanges()

	if err := h.eventStore.Append(ctx, streamID, events); err != nil {
		return err
	}

	return nil
}

// validate performs basic input validation
func (h *Handler) validate(cmd Command) error {
	if cmd.Name == "" {
		return ErrNameRequired
	}
	if cmd.Email == "" {
		return ErrEmailRequired
	}
	if cmd.Password == "" {
		return ErrPasswordRequired
	}
	return nil
}
