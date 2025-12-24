package persistence

import (
	"context"
	"database/sql"
)

// UnitOfWork defines the interface for managing database transactions.
// It provides transaction lifecycle management (Begin, Commit, Rollback)
// and access to the underlying transaction for repositories.
type UnitOfWork interface {
	// Begin starts a new transaction
	Begin(ctx context.Context) (Transaction, error)
}

// Transaction represents an active database transaction.
// It provides methods to commit or rollback the transaction,
// and access to the underlying SQL transaction for repositories.
type Transaction interface {
	// Commit commits the transaction
	Commit() error

	// Rollback rolls back the transaction
	Rollback() error

	// DB returns the underlying *sql.Tx for use by repositories
	// This allows repositories to execute queries within the transaction
	DB() *sql.Tx
}

// PostgresUnitOfWork is the PostgreSQL implementation of UnitOfWork
type PostgresUnitOfWork struct {
	db *sql.DB
}

// NewPostgresUnitOfWork creates a new PostgreSQL UnitOfWork
func NewPostgresUnitOfWork(db *sql.DB) *PostgresUnitOfWork {
	return &PostgresUnitOfWork{
		db: db,
	}
}

// Begin starts a new transaction
func (uow *PostgresUnitOfWork) Begin(ctx context.Context) (Transaction, error) {
	tx, err := uow.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
	if err != nil {
		return nil, err
	}

	return &postgresTransaction{
		tx: tx,
	}, nil
}

// postgresTransaction is the PostgreSQL implementation of Transaction
type postgresTransaction struct {
	tx *sql.Tx
}

// Commit commits the transaction
func (t *postgresTransaction) Commit() error {
	return t.tx.Commit()
}

// Rollback rolls back the transaction
func (t *postgresTransaction) Rollback() error {
	return t.tx.Rollback()
}

// DB returns the underlying *sql.Tx
func (t *postgresTransaction) DB() *sql.Tx {
	return t.tx
}
