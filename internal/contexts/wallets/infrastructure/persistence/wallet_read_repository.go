package persistence

import (
	"context"
	"database/sql"

	"payments.jordilaia.app/internal/contexts/wallets/features/getwallet"
	"payments.jordilaia.app/internal/contexts/wallets/features/listwallets"
)

// WalletReadRepository implements the read repositories for Wallet queries.
// It queries the wallets_read projection table and returns DTOs.
// Following CQRS, this is separate from the write repository.
type WalletReadRepository struct {
	db *sql.DB
}

// NewWalletReadRepository creates a new Wallet read repository
func NewWalletReadRepository(db *sql.DB) *WalletReadRepository {
	return &WalletReadRepository{db: db}
}

// FindById retrieves a wallet DTO by ID from the read model
func (r *WalletReadRepository) FindById(ctx context.Context, walletId string) (*getwallet.DTO, error) {
	var wallet getwallet.DTO
	query := `
		SELECT id, user_id, title, balance, currency, created_at, updated_at
		FROM wallets_read
		WHERE id = $1
	`
	err := r.db.QueryRowContext(ctx, query, walletId).Scan(
		&wallet.ID,
		&wallet.UserId,
		&wallet.Title,
		&wallet.Balance,
		&wallet.Currency,
		&wallet.CreatedAt,
		&wallet.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, getwallet.ErrWalletNotFound
		}
		return nil, err
	}

	return &wallet, nil
}

// List retrieves wallets with optional filtering and pagination
func (r *WalletReadRepository) List(ctx context.Context, userId string, limit, offset int) ([]listwallets.WalletDTO, int, error) {
	// Get total count
	var total int
	countQuery := `SELECT COUNT(*) FROM wallets_read WHERE user_id = $1`
	err := r.db.QueryRowContext(ctx, countQuery, userId).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get paginated results
	query := `
		SELECT id, user_id, title, balance, currency, created_at, updated_at
		FROM wallets_read
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.QueryContext(ctx, query, userId, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var wallets []listwallets.WalletDTO
	for rows.Next() {
		var wallet listwallets.WalletDTO
		err := rows.Scan(
			&wallet.ID,
			&wallet.UserId,
			&wallet.Title,
			&wallet.Balance,
			&wallet.Currency,
			&wallet.CreatedAt,
			&wallet.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		wallets = append(wallets, wallet)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return wallets, total, nil
}
