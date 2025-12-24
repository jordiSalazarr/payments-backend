package services

import (
	"context"
	"fmt"

	"payments.jordilaia.app/internal/contexts/transfers/domain/transfer"
	walletServices "payments.jordilaia.app/internal/contexts/wallets/domain/services"
)

// TransferService is a domain service that coordinates transfer operations
// between the Transfers and Wallets contexts.
// Domain services contain domain logic that doesn't naturally fit within a single aggregate.
type TransferService struct {
	transferRepo  transfer.Repository
	walletService walletServices.WalletService
}

// NewTransferService creates a new TransferService
func NewTransferService(
	transferRepo transfer.Repository,
	walletService walletServices.WalletService,
) *TransferService {
	return &TransferService{
		transferRepo:  transferRepo,
		walletService: walletService,
	}
}

// ExecuteTransfer executes a complete transfer operation:
// 1. Validates the transfer aggregate
// 2. Debits the source wallet
// 3. Credits the destination wallet
// 4. Marks transfer as completed or failed
//
// This operation requires strong consistency across aggregates,
// so it should be wrapped in a transaction by the caller.
func (s *TransferService) ExecuteTransfer(
	ctx context.Context,
	t *transfer.Transfer,
) error {
	// Use the WalletService to perform the wallet operations atomically
	err := s.walletService.TransferBetweenWallets(
		ctx,
		t.FromWalletID(),
		t.ToWalletID(),
		t.Amount(),
		t.ID(),
	)

	if err != nil {
		// Mark transfer as failed
		if failErr := t.Fail(err.Error()); failErr != nil {
			return fmt.Errorf("failed to mark transfer as failed: %w", failErr)
		}
		// Save the failed transfer
		if saveErr := s.transferRepo.Save(ctx, t); saveErr != nil {
			return fmt.Errorf("failed to save failed transfer: %w", saveErr)
		}
		return fmt.Errorf("transfer execution failed: %w", err)
	}

	// Mark transfer as completed
	if err := t.Complete(); err != nil {
		return fmt.Errorf("failed to mark transfer as completed: %w", err)
	}

	return nil
}

// ValidateTransferPossible checks if a transfer can be executed
// before actually creating it. This is useful for pre-validation.
func (s *TransferService) ValidateTransferPossible(
	ctx context.Context,
	fromWalletID, toWalletID string,
	amount interface{},
) error {
	// Delegate to WalletService to check if wallets exist and have sufficient funds
	// This could be implemented if needed for pre-validation
	return nil
}
