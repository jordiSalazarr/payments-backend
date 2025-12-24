package services

import (
	"context"
	"fmt"

	"payments.jordilaia.app/internal/contexts/wallets/domain/wallet"
	"payments.jordilaia.app/internal/shared/domain"
	"payments.jordilaia.app/internal/shared/domain/valueobjects"
	eventstore "payments.jordilaia.app/internal/shared/infrastructure/eventstore"
)

// WalletService is a domain service that coordinates operations across multiple wallet aggregates.
// Domain services contain domain logic that doesn't naturally fit within a single aggregate.
type WalletService interface {
	// TransferBetweenWallets performs an atomic transfer between two wallets
	TransferBetweenWallets(
		ctx context.Context,
		fromWalletID, toWalletID string,
		amount valueobjects.Money,
		transferID string,
	) error
}

// walletService is the concrete implementation
type walletService struct {
	eventStore eventstore.EventStore
}

// NewWalletService creates a new WalletService
func NewWalletService(eventStore eventstore.EventStore) WalletService {
	return &walletService{
		eventStore: eventStore,
	}
}

// TransferBetweenWallets executes an atomic transfer between two wallets:
// 1. Loads source wallet from event store
// 2. Loads destination wallet from event store
// 3. Debits source wallet
// 4. Credits destination wallet
// 5. Persists events for both wallets
//
// This operation should be wrapped in a transaction by the caller.
func (s *walletService) TransferBetweenWallets(
	ctx context.Context,
	fromWalletID, toWalletID string,
	amount valueobjects.Money,
	transferID string,
) error {
	// 1. Load source wallet
	fromWallet, err := s.loadWallet(ctx, fromWalletID)
	if err != nil {
		return fmt.Errorf("failed to load source wallet: %w", err)
	}

	// 2. Load destination wallet
	toWallet, err := s.loadWallet(ctx, toWalletID)
	if err != nil {
		return fmt.Errorf("failed to load destination wallet: %w", err)
	}

	// 3. Execute business logic - debit source
	if err := fromWallet.Debit(amount, transferID); err != nil {
		return fmt.Errorf("failed to debit source wallet: %w", err)
	}

	// 4. Execute business logic - credit destination
	if err := toWallet.Credit(amount, transferID); err != nil {
		// If credit fails, we should rollback (handled by transaction)
		return fmt.Errorf("failed to credit destination wallet: %w", err)
	}

	// 5. Persist events for source wallet
	fromStream := domain.WalletStream(fromWallet.ID()).String()
	if err := s.eventStore.Append(ctx, fromStream, fromWallet.PullChanges()); err != nil {
		return fmt.Errorf("failed to persist source wallet events: %w", err)
	}

	// 6. Persist events for destination wallet
	toStream := domain.WalletStream(toWallet.ID()).String()
	if err := s.eventStore.Append(ctx, toStream, toWallet.PullChanges()); err != nil {
		return fmt.Errorf("failed to persist destination wallet events: %w", err)
	}

	return nil
}

// loadWallet reconstructs a wallet aggregate from its event stream
func (s *walletService) loadWallet(ctx context.Context, walletID string) (*wallet.Wallet, error) {
	streamID := domain.WalletStream(walletID).String()
	events, err := s.eventStore.Load(ctx, streamID)
	if err != nil {
		return nil, fmt.Errorf("failed to load events for wallet %s: %w", walletID, err)
	}

	if len(events) == 0 {
		return nil, fmt.Errorf("wallet not found: %s", walletID)
	}

	w := &wallet.Wallet{}
	if err := w.LoadFromHistory(events); err != nil {
		return nil, fmt.Errorf("failed to reconstruct wallet from events: %w", err)
	}

	return w, nil
}
