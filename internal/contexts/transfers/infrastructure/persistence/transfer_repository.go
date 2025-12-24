package persistence

import (
	"context"
	"fmt"

	"payments.jordilaia.app/internal/contexts/transfers/domain/transfer"
	"payments.jordilaia.app/internal/shared/domain"
	eventstore "payments.jordilaia.app/internal/shared/infrastructure/eventstore"
)

// TransferRepository is the event-sourced implementation of transfer.Repository
type TransferRepository struct {
	eventStore eventstore.EventStore
}

// NewTransferRepository creates a new TransferRepository
func NewTransferRepository(eventStore eventstore.EventStore) *TransferRepository {
	return &TransferRepository{
		eventStore: eventStore,
	}
}

// Save persists the transfer aggregate by appending its events to the event store
func (r *TransferRepository) Save(ctx context.Context, t *transfer.Transfer) error {
	changes := t.PullChanges()
	if len(changes) == 0 {
		return nil // No changes to persist
	}

	streamID := domain.TransferStream(t.ID()).String()
	if err := r.eventStore.Append(ctx, streamID, changes); err != nil {
		return fmt.Errorf("failed to append events to stream %s: %w", streamID, err)
	}

	return nil
}

// Load reconstructs a transfer aggregate from its event stream
func (r *TransferRepository) Load(ctx context.Context, transferID string) (*transfer.Transfer, error) {
	streamID := domain.TransferStream(transferID).String()
	events, err := r.eventStore.Load(ctx, streamID)
	if err != nil {
		return nil, fmt.Errorf("failed to load events from stream %s: %w", streamID, err)
	}

	if len(events) == 0 {
		return nil, fmt.Errorf("transfer not found: %s", transferID)
	}

	t := &transfer.Transfer{}
	if err := t.LoadFromHistory(events); err != nil {
		return nil, fmt.Errorf("failed to reconstruct transfer from events: %w", err)
	}

	return t, nil
}

// Exists checks if a transfer exists in the event store
func (r *TransferRepository) Exists(ctx context.Context, transferID string) (bool, error) {
	streamID := domain.TransferStream(transferID).String()
	events, err := r.eventStore.Load(ctx, streamID)
	if err != nil {
		return false, fmt.Errorf("failed to check if transfer exists: %w", err)
	}

	return len(events) > 0, nil
}
