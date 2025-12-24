package getwallet

import "context"

// Handler handles the GetWallet query.
type Handler struct {
	readRepo ReadRepository
}

// NewHandler creates a new GetWallet query handler.
func NewHandler(readRepo ReadRepository) *Handler {
	return &Handler{
		readRepo: readRepo,
	}
}

// Handle executes the GetWallet query.
// CQRS: Queries return data from read models, never from event-sourced aggregates.
func (h *Handler) Handle(ctx context.Context, query Query) (*DTO, error) {
	return h.readRepo.FindById(ctx, query.WalletId)
}
