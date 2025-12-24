package creditwallet

import (
	"context"

	"payments.jordilaia.app/internal/contexts/wallets/domain/wallet"
	"payments.jordilaia.app/internal/shared/domain/valueobjects"
)

// Handler handles the CreditWallet command.
type Handler struct {
	walletRepo wallet.Repository
}

// NewHandler creates a new CreditWallet command handler.
func NewHandler(walletRepo wallet.Repository) *Handler {
	return &Handler{
		walletRepo: walletRepo,
	}
}

// Handle executes the CreditWallet command.
// CQRS: Commands return only errors, never data.
func (h *Handler) Handle(ctx context.Context, cmd Command) error {
	// Load the wallet aggregate from event store
	w, err := h.walletRepo.Load(ctx, cmd.WalletId)
	if err != nil {
		return err
	}

	// Create amount value object
	amount, err := valueobjects.NewMoney(cmd.Amount, cmd.Currency)
	if err != nil {
		return err
	}

	// Execute domain logic
	err = w.Credit(amount, cmd.TransferId)
	if err != nil {
		return err
	}

	// Persist new events
	err = h.walletRepo.Save(ctx, w)
	if err != nil {
		return err
	}

	return nil
}
