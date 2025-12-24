package getuser

import "context"

// Handler handles the GetUser query following CQRS principles.
// It queries the read model (projection) directly, not the domain aggregate.
type Handler struct {
	readRepo ReadRepository
}

// NewHandler creates a new GetUser handler
func NewHandler(readRepo ReadRepository) *Handler {
	return &Handler{
		readRepo: readRepo,
	}
}

// Handle executes the GetUser query.
// Following CQRS principles, queries return data (DTOs) from read models.
func (h *Handler) Handle(ctx context.Context, query Query) (*UserDTO, error) {
	if query.Email == "" {
		return nil, ErrEmailRequired
	}

	return h.readRepo.GetByEmail(ctx, query.Email)
}
