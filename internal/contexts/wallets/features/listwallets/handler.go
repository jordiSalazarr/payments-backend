package listwallets

import "context"

// Handler handles the ListWallets query.
type Handler struct {
	readRepo ReadRepository
}

// NewHandler creates a new ListWallets query handler.
func NewHandler(readRepo ReadRepository) *Handler {
	return &Handler{
		readRepo: readRepo,
	}
}

// Handle executes the ListWallets query.
// CQRS: Queries return data from read models, never from event-sourced aggregates.
func (h *Handler) Handle(ctx context.Context, query Query) (*DTO, error) {
	// Apply default pagination if not specified
	limit := query.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	offset := query.Offset
	if offset < 0 {
		offset = 0
	}

	// Query the read model
	wallets, total, err := h.readRepo.List(ctx, query.UserId, limit, offset)
	if err != nil {
		return nil, err
	}

	return &DTO{
		Wallets: wallets,
		Total:   total,
	}, nil
}
