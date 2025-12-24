package persistence

import (
	"context"
	"database/sql"

	"payments.jordilaia.app/internal/contexts/wallets/domain/wallet"
	"payments.jordilaia.app/internal/shared/domain"
	shared "payments.jordilaia.app/internal/shared/infrastructure/eventstore"
)

// WalletRepository is the event-sourced repository for Wallet aggregates.
// It implements the wallet.Repository interface (hexagonal architecture port).
type WalletRepository struct {
	eventStore shared.EventStore
	db         *sql.DB
}

// NewWalletRepository creates a new event-sourced Wallet repository
func NewWalletRepository(eventStore shared.EventStore, db *sql.DB) *WalletRepository {
	return &WalletRepository{
		eventStore: eventStore,
		db:         db,
	}
}

// Save persists a Wallet aggregate by appending its uncommitted events to the event store
func (r *WalletRepository) Save(ctx context.Context, w *wallet.Wallet) error {
	// Get uncommitted events from aggregate
	domainEvents := w.PullChanges()
	if len(domainEvents) == 0 {
		return nil // Nothing to save
	}

	// Append events to stream
	streamID := domain.WalletStream(w.ID()).String()
	return r.eventStore.Append(ctx, streamID, domainEvents)
}

// Load reconstructs a Wallet aggregate from its event stream
func (r *WalletRepository) Load(ctx context.Context, walletID string) (*wallet.Wallet, error) {
	// Load events from stream
	streamID := domain.WalletStream(walletID).String()
	events, err := r.eventStore.Load(ctx, streamID)
	if err != nil {
		return nil, err
	}

	if len(events) == 0 {
		return nil, wallet.ErrWalletNotFound
	}

	// Reconstruct aggregate from history
	w := &wallet.Wallet{}
	if err := w.LoadFromHistory(events); err != nil {
		return nil, err
	}

	return w, nil
}

// ExistsByUserId checks if a wallet already exists for the given user
// This queries the wallets_read table to check for existing wallets
func (r *WalletRepository) ExistsByUserId(ctx context.Context, userId string) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM wallets_read WHERE user_id = $1)"
	err := r.db.QueryRowContext(ctx, query, userId).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}
