package createtransfer

import (
	"context"
	"fmt"

	"payments.jordilaia.app/internal/contexts/transfers/domain/services"
	"payments.jordilaia.app/internal/contexts/transfers/domain/transfer"
	"payments.jordilaia.app/internal/shared/domain/valueobjects"
)

// Handler orchestrates the CreateTransfer use case
// Following CQRS principles: commands return error only, no data
type Handler struct {
	transferService *services.TransferService
}

// NewHandler creates a new CreateTransfer handler
func NewHandler(transferService *services.TransferService) *Handler {
	return &Handler{
		transferService: transferService,
	}
}

// Handle executes the CreateTransfer command
// Returns error only (CQRS principle)
func (h *Handler) Handle(ctx context.Context, cmd Command) error {
	// 1. Validate command
	if err := h.validate(cmd); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}

	// 2. Create value objects
	category, err := transfer.NewCategory(cmd.Category)
	if err != nil {
		return fmt.Errorf("invalid category: %w", err)
	}

	amount, err := valueobjects.NewMoney(int64(cmd.Amount), cmd.Currency)
	if err != nil {
		return fmt.Errorf("invalid money: %w", err)
	}
	direction := transfer.NewDirection(cmd.Direction)

	// 3. Create transfer aggregate (domain logic)
	t, err := transfer.NewTransfer(
		cmd.Name,
		cmd.Description,
		category,
		amount,
		cmd.FromWalletID,
		cmd.ToWalletID,
		direction,
	)
	if err != nil {
		return fmt.Errorf("failed to create transfer: %w", err)
	}

	// 4. Execute transfer via domain service
	// The domain service coordinates with the Wallets context
	// and marks the transfer as completed or failed
	if err := h.transferService.ExecuteTransfer(ctx, t); err != nil {
		return fmt.Errorf("failed to execute transfer: %w", err)
	}

	return nil
}

// validate performs feature-specific validation
func (h *Handler) validate(cmd Command) error {
	if cmd.Name == "" {
		return transfer.ErrInvalidName
	}
	if cmd.Description == "" {
		return transfer.ErrInvalidDescription
	}
	if cmd.Category == "" {
		return transfer.ErrInvalidCategory
	}
	if cmd.FromWalletID == "" {
		return transfer.ErrInvalidFromWallet
	}
	if cmd.ToWalletID == "" {
		return transfer.ErrInvalidToWallet
	}
	if cmd.FromWalletID == cmd.ToWalletID {
		return transfer.ErrSameWallet
	}
	if cmd.Amount <= 0 {
		return transfer.ErrInvalidAmount
	}
	if cmd.Currency == "" {
		return fmt.Errorf("currency cannot be empty")
	}
	if cmd.Direction == "" {
		return fmt.Errorf("direction cannot be empty")
	}
	return nil
}
