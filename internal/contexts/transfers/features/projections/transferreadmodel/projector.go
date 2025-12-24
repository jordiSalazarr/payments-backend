package transferreadmodel

import (
	"context"
	"fmt"

	"payments.jordilaia.app/internal/contexts/transfers/domain/transfer"
	"payments.jordilaia.app/internal/shared/domain"
)

// Projector handles domain events to build the transfer read model
type Projector struct {
	repo Repository
}

// NewProjector creates a new transfer read model projector
func NewProjector(repo Repository) *Projector {
	return &Projector{
		repo: repo,
	}
}

// Handle processes domain events to update the read model
func (p *Projector) Handle(ctx context.Context, event domain.DomainEvent) error {
	switch e := event.(type) {
	case transfer.TransferCreated:
		return p.onTransferCreated(ctx, e)
	case transfer.TransferCompleted:
		return p.onTransferCompleted(ctx, e)
	case transfer.TransferFailed:
		return p.onTransferFailed(ctx, e)
	default:
		// Not our event, ignore
		return nil
	}
}

// onTransferCreated handles the TransferCreated event
func (p *Projector) onTransferCreated(ctx context.Context, e transfer.TransferCreated) error {
	model := &Model{
		ID:           e.TransferID,
		Name:         e.Name,
		Description:  e.Description,
		Category:     e.Category,
		Amount:       e.Amount.Amount(),
		Currency:     e.Amount.Currency(),
		FromWalletID: e.FromWalletID,
		ToWalletID:   e.ToWalletID,
		Status:       "CREATED",
		Direction:    e.Direction,
		CreatedAt:    e.CreatedAt,
		UpdatedAt:    e.CreatedAt,
	}

	if err := p.repo.Insert(ctx, model); err != nil {
		return fmt.Errorf("failed to insert transfer read model: %w", err)
	}

	return nil
}

// onTransferCompleted handles the TransferCompleted event
func (p *Projector) onTransferCompleted(ctx context.Context, e transfer.TransferCompleted) error {
	err := p.repo.Update(ctx, e.TransferID, func(m *Model) {
		m.Status = "COMPLETED"
		m.CompletedAt = &e.CompletedAt
		m.UpdatedAt = e.CompletedAt
	})

	if err != nil {
		return fmt.Errorf("failed to update transfer read model: %w", err)
	}

	return nil
}

// onTransferFailed handles the TransferFailed event
func (p *Projector) onTransferFailed(ctx context.Context, e transfer.TransferFailed) error {
	err := p.repo.Update(ctx, e.TransferID, func(m *Model) {
		m.Status = "FAILED"
		m.UpdatedAt = e.FailedAt
	})

	if err != nil {
		return fmt.Errorf("failed to update transfer read model: %w", err)
	}

	return nil
}
