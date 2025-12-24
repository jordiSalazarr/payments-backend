package internal

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kurrent-io/KurrentDB-Client-Go/kurrentdb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIdempotencyTracking verifies that the same event can be processed by multiple handlers
// but each handler only processes it once
func TestIdempotencyTracking(t *testing.T) {
	// Skip if integration test flag is not set
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	// Setup test database
	db := setupTestDB(t)
	defer db.Close()

	// Create test event
	eventID := uuid.New()
	testEvent := createMockRecordedEvent(eventID, "TestEvent", 100)

	// Track handler executions
	handler1Called := 0
	handler2Called := 0

	// Handler 1
	handler1 := func(ctx context.Context, tx *sql.Tx, e *kurrentdb.RecordedEvent) error {
		handler1Called++
		return nil
	}

	// Handler 2 (different handler, same event)
	handler2 := func(ctx context.Context, tx *sql.Tx, e *kurrentdb.RecordedEvent) error {
		handler2Called++
		return nil
	}

	// Create runner
	runner := &Runner{
		db:  db,
		log: func(format string, args ...any) { t.Logf(format, args...) },
	}

	// Register two different projectors that both handle the same event type
	projector1 := registered{
		name: "projector_1",
		opts: Options{
			DeduplicateIDs: true,
			BatchSize:      1,
		},
		handlers: map[string]Handler{
			"TestEvent": handler1,
		},
	}

	projector2 := registered{
		name: "projector_2",
		opts: Options{
			DeduplicateIDs: true,
			BatchSize:      1,
		},
		handlers: map[string]Handler{
			"TestEvent": handler2,
		},
	}

	// Test 1: Both projectors should process the same event once
	t.Run("different projectors can process same event", func(t *testing.T) {
		// Projector 1 processes event
		err := runner.applyOne(ctx, projector1, testEvent)
		require.NoError(t, err)
		assert.Equal(t, 1, handler1Called, "Handler 1 should be called once")

		// Projector 2 processes same event
		err = runner.applyOne(ctx, projector2, testEvent)
		require.NoError(t, err)
		assert.Equal(t, 1, handler2Called, "Handler 2 should be called once")

		// Verify both records exist in processed_events
		var count int
		err = db.QueryRow(`SELECT COUNT(*) FROM processed_events WHERE event_id = $1`, eventID).Scan(&count)
		require.NoError(t, err)
		assert.Equal(t, 2, count, "Should have 2 records (one per projector)")
	})

	// Test 2: Same projector should NOT process event twice
	t.Run("same projector skips duplicate events", func(t *testing.T) {
		// Reset counters
		handler1Called = 0
		handler2Called = 0

		// Projector 1 tries to process same event again
		err := runner.applyOne(ctx, projector1, testEvent)
		require.NoError(t, err)
		assert.Equal(t, 0, handler1Called, "Handler 1 should NOT be called for duplicate")

		// Projector 2 tries to process same event again
		err = runner.applyOne(ctx, projector2, testEvent)
		require.NoError(t, err)
		assert.Equal(t, 0, handler2Called, "Handler 2 should NOT be called for duplicate")

		// Verify still only 2 records (no duplicates added)
		var count int
		err = db.QueryRow(`SELECT COUNT(*) FROM processed_events WHERE event_id = $1`, eventID).Scan(&count)
		require.NoError(t, err)
		assert.Equal(t, 2, count, "Should still have 2 records (no duplicates)")
	})

	// Test 3: Verify composite key uniqueness
	t.Run("composite key prevents duplicates within same projector", func(t *testing.T) {
		// Manually try to insert duplicate
		_, err := db.Exec(`
			INSERT INTO processed_events (projector_name, event_id, processed_at)
			VALUES ($1, $2, $3)
		`, "projector_1", eventID, time.Now())

		// Should fail due to primary key constraint
		assert.Error(t, err, "Should fail to insert duplicate")
		assert.Contains(t, err.Error(), "duplicate key", "Error should mention duplicate key")
	})

	// Test 4: New event should be processed by both
	t.Run("new event is processed by all projectors", func(t *testing.T) {
		// Reset counters
		handler1Called = 0
		handler2Called = 0

		// Create new event
		newEventID := uuid.New()
		newEvent := createMockRecordedEvent(newEventID, "TestEvent", 101)

		// Both projectors should process it
		err := runner.applyOne(ctx, projector1, newEvent)
		require.NoError(t, err)
		assert.Equal(t, 1, handler1Called, "Handler 1 should process new event")

		err = runner.applyOne(ctx, projector2, newEvent)
		require.NoError(t, err)
		assert.Equal(t, 1, handler2Called, "Handler 2 should process new event")

		// Verify new records exist
		var count int
		err = db.QueryRow(`SELECT COUNT(*) FROM processed_events WHERE event_id = $1`, newEventID).Scan(&count)
		require.NoError(t, err)
		assert.Equal(t, 2, count, "Should have 2 records for new event")
	})
}

// TestIdempotencyWithoutDeduplication verifies that when DeduplicateIDs is false,
// events can be processed multiple times
func TestIdempotencyWithoutDeduplication(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	eventID := uuid.New()
	testEvent := createMockRecordedEvent(eventID, "TestEvent", 200)

	handlerCalled := 0
	handler := func(ctx context.Context, tx *sql.Tx, e *kurrentdb.RecordedEvent) error {
		handlerCalled++
		return nil
	}

	runner := &Runner{
		db:  db,
		log: func(format string, args ...any) { t.Logf(format, args...) },
	}

	projector := registered{
		name: "projector_no_dedup",
		opts: Options{
			DeduplicateIDs: false, // Deduplication disabled
			BatchSize:      1,
		},
		handlers: map[string]Handler{
			"TestEvent": handler,
		},
	}

	// Process event twice
	err := runner.applyOne(ctx, projector, testEvent)
	require.NoError(t, err)
	assert.Equal(t, 1, handlerCalled, "Handler called first time")

	err = runner.applyOne(ctx, projector, testEvent)
	require.NoError(t, err)
	assert.Equal(t, 2, handlerCalled, "Handler called second time (no deduplication)")

	// Verify no records in processed_events
	var count int
	err = db.QueryRow(`SELECT COUNT(*) FROM processed_events WHERE projector_name = $1`, "projector_no_dedup").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 0, count, "Should have no records when deduplication is disabled")
}

// TestOffsetTracking verifies that offsets are properly tracked per projector
func TestOffsetTracking(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	runner := &Runner{
		db:  db,
		log: func(format string, args ...any) { t.Logf(format, args...) },
	}

	// Process events at different positions
	projector := registered{
		name: "offset_test_projector",
		opts: Options{
			DeduplicateIDs: true,
			BatchSize:      1,
		},
		handlers: map[string]Handler{
			"TestEvent": func(ctx context.Context, tx *sql.Tx, e *kurrentdb.RecordedEvent) error {
				return nil
			},
		},
	}

	// Process event at position 100
	event1 := createMockRecordedEvent(uuid.New(), "TestEvent", 100)
	err := runner.applyOne(ctx, projector, event1)
	require.NoError(t, err)

	// Check offset
	offset, err := runner.loadOffset(ctx, "offset_test_projector")
	require.NoError(t, err)
	assert.Equal(t, int64(100), offset, "Offset should be 100")

	// Process event at position 200
	event2 := createMockRecordedEvent(uuid.New(), "TestEvent", 200)
	err = runner.applyOne(ctx, projector, event2)
	require.NoError(t, err)

	// Check offset updated
	offset, err = runner.loadOffset(ctx, "offset_test_projector")
	require.NoError(t, err)
	assert.Equal(t, int64(200), offset, "Offset should be 200")
}

// Helper functions

func setupTestDB(t *testing.T) *sql.DB {
	// Note: This requires a test database to be configured
	// You may need to adjust connection string based on your test environment
	db, err := sql.Open("pgx", "postgres://postgres:postgres@localhost:5432/payments_test?sslmode=disable")
	require.NoError(t, err)

	// Create tables
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS processed_events (
			projector_name TEXT NOT NULL,
			event_id UUID NOT NULL,
			processed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			PRIMARY KEY (projector_name, event_id)
		);

		CREATE TABLE IF NOT EXISTS projection_offsets (
			projector_name TEXT PRIMARY KEY,
			last_commit_pos BIGINT NOT NULL DEFAULT 0,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
	`)
	require.NoError(t, err)

	// Clean tables before test
	_, err = db.Exec(`
		TRUNCATE TABLE processed_events, projection_offsets;
	`)
	require.NoError(t, err)

	return db
}

func createMockRecordedEvent(eventID uuid.UUID, eventType string, position uint64) *kurrentdb.RecordedEvent {
	return &kurrentdb.RecordedEvent{
		EventID:   eventID,
		EventType: eventType,
		Position: kurrentdb.Position{
			Commit:  position,
			Prepare: position,
		},
		Data:         []byte(`{}`),
		Metadata:     []byte(`{}`),
		CreatedDate:  time.Now(),
		ContentType:  "application/json",
		StreamID:     "test-stream",
		EventNumber:  position,
		IsResolved:   false,
		SystemMetadata: map[string]interface{}{},
	}
}
