package persistence

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var (
	// ErrEventAlreadyProcessed indicates that an event has already been processed
	ErrEventAlreadyProcessed = errors.New("event already processed")
)

// IdempotencyService tracks which events have been processed to prevent duplicate processing
// Each handler (projector/event handler) tracks its own processed events independently
type IdempotencyService interface {
	// MarkEventProcessed marks an event as processed within a transaction
	MarkEventProcessed(ctx context.Context, tx *sql.Tx, eventID string, projectorName string) error

	// IsEventProcessed checks if an event has already been processed by a specific handler
	IsEventProcessed(ctx context.Context, eventID string, projectorName string) (bool, error)
}

// PostgresIdempotencyService is the PostgreSQL implementation of IdempotencyService
type PostgresIdempotencyService struct {
	db *sql.DB
}

// NewPostgresIdempotencyService creates a new PostgreSQL idempotency service
func NewPostgresIdempotencyService(db *sql.DB) *PostgresIdempotencyService {
	return &PostgresIdempotencyService{
		db: db,
	}
}

// MarkEventProcessed marks an event as processed within a transaction
// This should be called within the same transaction as the projection update
func (s *PostgresIdempotencyService) MarkEventProcessed(ctx context.Context, tx *sql.Tx, eventID string, projectorName string) error {
	query := `
		INSERT INTO processed_events (projector_name, event_id, processed_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (projector_name, event_id) DO NOTHING
	`

	_, err := tx.ExecContext(ctx, query, projectorName, eventID)
	if err != nil {
		return fmt.Errorf("failed to mark event as processed: %w", err)
	}

	return nil
}

// IsEventProcessed checks if an event has already been processed by a specific handler
func (s *PostgresIdempotencyService) IsEventProcessed(ctx context.Context, eventID string, projectorName string) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1 FROM processed_events
			WHERE projector_name = $1 AND event_id = $2
		)
	`

	var exists bool
	err := s.db.QueryRowContext(ctx, query, projectorName, eventID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check if event is processed: %w", err)
	}

	return exists, nil
}

// EnsureProcessedEventsTableExists creates the processed_events table if it doesn't exist
// Note: This is kept for backwards compatibility, but the schema should be managed via migrations
func EnsureProcessedEventsTableExists(db *sql.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS processed_events (
			projector_name TEXT NOT NULL,
			event_id UUID NOT NULL,
			processed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			PRIMARY KEY (projector_name, event_id)
		);

		CREATE INDEX IF NOT EXISTS idx_processed_events_event_id ON processed_events(event_id);
		CREATE INDEX IF NOT EXISTS idx_processed_events_projector_name ON processed_events(projector_name);
		CREATE INDEX IF NOT EXISTS idx_processed_events_processed_at ON processed_events(processed_at);
	`

	_, err := db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create processed_events table: %w", err)
	}

	return nil
}
