package persistence

import (
	"context"
	"database/sql"
	"fmt"

	"payments.jordilaia.app/internal/contexts/transfers/features/projections/transferreadmodel"
)

// TransferReadRepository implements the read model repository using PostgreSQL
type TransferReadRepository struct {
	db *sql.DB
}

// NewTransferReadRepository creates a new TransferReadRepository
func NewTransferReadRepository(db *sql.DB) *TransferReadRepository {
	return &TransferReadRepository{
		db: db,
	}
}

// Insert creates a new transfer read model
func (r *TransferReadRepository) Insert(ctx context.Context, model *transferreadmodel.Model) error {
	query := `
		INSERT INTO transfers_read (
			id, name, description, category, amount, currency,
			from_wallet_id, to_wallet_id, status, direction,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`

	_, err := r.db.ExecContext(ctx, query,
		model.ID,
		model.Name,
		model.Description,
		model.Category,
		model.Amount,
		model.Currency,
		model.FromWalletID,
		model.ToWalletID,
		model.Status,
		model.Direction,
		model.CreatedAt,
		model.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to insert transfer read model: %w", err)
	}

	return nil
}

// Update updates an existing transfer read model
func (r *TransferReadRepository) Update(ctx context.Context, transferID string, updateFn func(*transferreadmodel.Model)) error {
	// Start transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Load current model
	model, err := r.getByIDWithTx(ctx, tx, transferID)
	if err != nil {
		return err
	}

	// Apply updates
	updateFn(model)

	// Persist changes
	query := `
		UPDATE transfers_read
		SET status = $1, completed_at = $2, updated_at = $3
		WHERE id = $4
	`

	_, err = tx.ExecContext(ctx, query,
		model.Status,
		model.CompletedAt,
		model.UpdatedAt,
		model.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update transfer read model: %w", err)
	}

	return tx.Commit()
}

// GetByID retrieves a transfer by ID
func (r *TransferReadRepository) GetByID(ctx context.Context, transferID string) (*transferreadmodel.Model, error) {
	return r.getByIDWithTx(ctx, r.db, transferID)
}

// getByIDWithTx is a helper that works with both *sql.DB and *sql.Tx
func (r *TransferReadRepository) getByIDWithTx(ctx context.Context, executor interface {
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
}, transferID string) (*transferreadmodel.Model, error) {
	query := `
		SELECT id, name, description, category, amount, currency,
			   from_wallet_id, to_wallet_id, status, direction,
			   created_at, updated_at, completed_at
		FROM transfers_read
		WHERE id = $1
	`

	model := &transferreadmodel.Model{}
	var completedAt sql.NullTime

	err := executor.QueryRowContext(ctx, query, transferID).Scan(
		&model.ID,
		&model.Name,
		&model.Description,
		&model.Category,
		&model.Amount,
		&model.Currency,
		&model.FromWalletID,
		&model.ToWalletID,
		&model.Status,
		&model.Direction,
		&model.CreatedAt,
		&model.UpdatedAt,
		&completedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("transfer not found: %s", transferID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get transfer: %w", err)
	}

	if completedAt.Valid {
		model.CompletedAt = &completedAt.Time
	}

	return model, nil
}

// GetByWallet retrieves all transfers for a wallet
func (r *TransferReadRepository) GetByWallet(ctx context.Context, walletID string) ([]*transferreadmodel.Model, error) {
	query := `
		SELECT id, name, description, category, amount, currency,
			   from_wallet_id, to_wallet_id, status, direction,
			   created_at, updated_at, completed_at
		FROM transfers_read
		WHERE from_wallet_id = $1 OR to_wallet_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, walletID)
	if err != nil {
		return nil, fmt.Errorf("failed to query transfers: %w", err)
	}
	defer rows.Close()

	var transfers []*transferreadmodel.Model
	for rows.Next() {
		model := &transferreadmodel.Model{}
		var completedAt sql.NullTime

		err := rows.Scan(
			&model.ID,
			&model.Name,
			&model.Description,
			&model.Category,
			&model.Amount,
			&model.Currency,
			&model.FromWalletID,
			&model.ToWalletID,
			&model.Status,
			&model.Direction,
			&model.CreatedAt,
			&model.UpdatedAt,
			&completedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan transfer: %w", err)
		}

		if completedAt.Valid {
			model.CompletedAt = &completedAt.Time
		}

		transfers = append(transfers, model)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating transfers: %w", err)
	}

	return transfers, nil
}

// Delete removes a transfer read model
func (r *TransferReadRepository) Delete(ctx context.Context, transferID string) error {
	query := `DELETE FROM transfers_read WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, transferID)
	if err != nil {
		return fmt.Errorf("failed to delete transfer read model: %w", err)
	}

	return nil
}
