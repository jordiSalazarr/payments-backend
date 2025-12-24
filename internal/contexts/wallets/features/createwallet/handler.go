package createwallet

import (
	"context"

	"payments.jordilaia.app/internal/contexts/wallets/domain/wallet"
	"payments.jordilaia.app/internal/shared/domain/valueobjects"
)

// Handler handles the CreateWallet command.
type Handler struct {
	walletRepo wallet.Repository
}

// NewHandler creates a new CreateWallet command handler.
func NewHandler(walletRepo wallet.Repository) *Handler {
	return &Handler{
		walletRepo: walletRepo,
	}
}

// Handle executes the CreateWallet command.
// CQRS: Commands return only errors, never data.
func (h *Handler) Handle(ctx context.Context, cmd Command) error {
	// Validate command
	if cmd.UserId == "" {
		return wallet.ErrInvalidUserId
	}
	if cmd.Title == "" {
		return wallet.ErrInvalidTitle
	}

	// Create initial balance value object
	initialBalance, err := valueobjects.NewMoney(cmd.InitialBalance, cmd.Currency)
	if err != nil {
		return err
	}

	// Create the wallet aggregate
	w, err := wallet.NewWallet(cmd.UserId, cmd.Title, initialBalance)
	if err != nil {
		return err
	}

	// Persist the wallet (saves events to event store)
	err = h.walletRepo.Save(ctx, w)
	if err != nil {
		return err
	}

	return nil
}
