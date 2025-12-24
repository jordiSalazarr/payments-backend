package walletreadmodel

import (
	"context"
	"database/sql"

	"payments.jordilaia.app/internal/contexts/wallets/domain/wallet"
	"payments.jordilaia.app/internal/shared/domain"
)

// Projector projects Wallet domain events into the wallets_read table (read model).
// It implements the event handler pattern for CQRS read model updates.
type Projector struct {
	db *sql.DB
}

// NewProjector creates a new Wallet read model projector
func NewProjector(db *sql.DB) *Projector {
	return &Projector{db: db}
}

// Handle processes a domain event and updates the read model accordingly
func (p *Projector) Handle(ctx context.Context, event domain.DomainEvent) error {
	switch e := event.(type) {
	case *wallet.WalletCreated:
		return p.onWalletCreated(ctx, e)
	case wallet.WalletCreated:
		return p.onWalletCreated(ctx, &e)
	case *wallet.WalletCredited:
		return p.onWalletCredited(ctx, e)
	case wallet.WalletCredited:
		return p.onWalletCredited(ctx, &e)
	case *wallet.WalletDebited:
		return p.onWalletDebited(ctx, e)
	case wallet.WalletDebited:
		return p.onWalletDebited(ctx, &e)
	default:
		// Ignore events we don't handle
		return nil
	}
}

// onWalletCreated handles the WalletCreated event by inserting into wallets_read table
func (p *Projector) onWalletCreated(ctx context.Context, e *wallet.WalletCreated) error {
	query := `
		INSERT INTO wallets_read (id, user_id, title, balance, currency, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO NOTHING
	`
	_, err := p.db.ExecContext(
		ctx,
		query,
		e.WalletId,
		e.UserId,
		e.Title,
		e.InitialBalance.Amount(),
		e.InitialBalance.Currency(),
		e.CreatedAt,
		e.CreatedAt,
	)
	return err
}

// onWalletCredited handles the WalletCredited event by updating the balance
func (p *Projector) onWalletCredited(ctx context.Context, e *wallet.WalletCredited) error {
	query := `
		UPDATE wallets_read
		SET balance = balance + $1,
		    updated_at = $2
		WHERE id = $3
	`
	_, err := p.db.ExecContext(
		ctx,
		query,
		e.Amount,
		e.CreditedAt,
		e.WalletId,
	)
	return err
}

// onWalletDebited handles the WalletDebited event by updating the balance
func (p *Projector) onWalletDebited(ctx context.Context, e *wallet.WalletDebited) error {
	query := `
		UPDATE wallets_read
		SET balance = balance - $1,
		    updated_at = $2
		WHERE id = $3
	`
	_, err := p.db.ExecContext(
		ctx,
		query,
		e.Amount.Amount(),
		e.DebitedAt,
		e.WalletId,
	)
	return err
}

// OnWalletCreated is the exported version for external registration
func (p *Projector) OnWalletCreated(ctx context.Context, e interface{}) error {
	switch event := e.(type) {
	case *wallet.WalletCreated:
		return p.onWalletCreated(ctx, event)
	case wallet.WalletCreated:
		return p.onWalletCreated(ctx, &event)
	default:
		if de, ok := e.(domain.DomainEvent); ok {
			return p.Handle(ctx, de)
		}
		return nil
	}
}

// OnWalletCredited is the exported version for external registration
func (p *Projector) OnWalletCredited(ctx context.Context, e interface{}) error {
	switch event := e.(type) {
	case *wallet.WalletCredited:
		return p.onWalletCredited(ctx, event)
	case wallet.WalletCredited:
		return p.onWalletCredited(ctx, &event)
	default:
		if de, ok := e.(domain.DomainEvent); ok {
			return p.Handle(ctx, de)
		}
		return nil
	}
}

// OnWalletDebited is the exported version for external registration
func (p *Projector) OnWalletDebited(ctx context.Context, e interface{}) error {
	switch event := e.(type) {
	case *wallet.WalletDebited:
		return p.onWalletDebited(ctx, event)
	case wallet.WalletDebited:
		return p.onWalletDebited(ctx, &event)
	default:
		if de, ok := e.(domain.DomainEvent); ok {
			return p.Handle(ctx, de)
		}
		return nil
	}
}

// SubscribedEvents returns the list of event names this projector handles
func (p *Projector) SubscribedEvents() []string {
	return []string{
		wallet.EventTypeWalletCreated,
		wallet.EventTypeWalletCredited,
		wallet.EventTypeWalletDebited,
	}
}
