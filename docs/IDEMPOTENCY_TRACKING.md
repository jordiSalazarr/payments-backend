# Idempotency Tracking in Event-Sourced System

## Overview

This document explains how idempotency tracking is implemented in the paymentsLaia system to ensure that events are processed exactly once by each handler/projector.

## Problem Statement

In an event-sourced system with multiple projectors and event handlers:
- **Multiple handlers** may need to process the same event
- **Replay scenarios** (rebuilding projections, recovery from failures) require reprocessing events
- **At-least-once delivery** guarantees mean events may be delivered multiple times
- Each handler must track **which events it has already processed** independently

## Solution: Composite Key Idempotency

### Database Schema

The system uses a `processed_events` table with a **composite primary key**:

```sql
CREATE TABLE processed_events (
  projector_name   TEXT NOT NULL,     -- Handler/projector name
  event_id         UUID NOT NULL,     -- Unique event identifier
  processed_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (projector_name, event_id)
);
```

**Why composite key?**
- Same event can be processed by multiple handlers
- Each handler (projector) independently tracks its progress
- Prevents duplicate processing within a handler
- Supports rebuilding individual projections without affecting others

### How It Works

1. **Event arrives** from event store subscription
2. **Check if processed**: Query `processed_events` for `(projector_name, event_id)`
3. **Skip if duplicate**: If already processed, update offset and move to next event
4. **Mark as processed**: Insert record into `processed_events` within transaction
5. **Execute handler**: Process the event (update read model, trigger side effects, etc.)
6. **Update offset**: Record the stream position for this projector
7. **Commit transaction**: Atomic commit ensures consistency

### Implementation in `internal/projections.go`

```go
func (r *Runner) applyOne(ctx context.Context, p registered, re *kurrentdb.RecordedEvent) error {
    tx, err := r.db.BeginTx(ctx, &sql.TxOptions{})
    if err != nil {
        return err
    }
    defer func() {
        if err != nil {
            _ = tx.Rollback()
        }
    }()

    // Check if already processed (when DeduplicateIDs is enabled)
    if p.opts.DeduplicateIDs {
        var alreadyProcessed bool
        err = tx.QueryRowContext(ctx,
            `SELECT EXISTS(SELECT 1 FROM processed_events
             WHERE projector_name = $1 AND event_id = $2)`,
            p.name, re.EventID).Scan(&alreadyProcessed)

        if alreadyProcessed {
            // Skip processing, just update offset
            r.updateOffset(ctx, tx, p.name, int64(re.Position.Commit))
            return tx.Commit()
        }

        // Mark as processed BEFORE handling (at-most-once semantics)
        tx.ExecContext(ctx,
            `INSERT INTO processed_events(projector_name, event_id, processed_at)
             VALUES ($1, $2, now())`,
            p.name, re.EventID)
    }

    // Execute handler
    h, ok := p.handlers[re.EventType]
    if ok {
        if err = h(ctx, tx, re); err != nil {
            return fmt.Errorf("handler(%s): %w", re.EventType, err)
        }
    }

    // Update offset and commit
    r.updateOffset(ctx, tx, p.name, int64(re.Position.Commit))
    return tx.Commit()
}
```

## Registration Example

Enable idempotency tracking by setting `DeduplicateIDs: true` in projector options:

```go
r.Register(
    "wallet_projector",
    internal.Options{
        EventTypes:     []string{"WalletCreated", "WalletCredited", "WalletDebited"},
        DeduplicateIDs: true,  // Enable idempotency tracking
        ForceFromStart: false,
    },
    internal.Handle("WalletCreated", onWalletCreated),
    internal.Handle("WalletCredited", onWalletCredited),
    internal.Handle("WalletDebited", onWalletDebited),
)
```

## Key Features

### 1. Per-Handler Tracking
Each projector/handler tracks its own processed events:
- `wallet_projector` can process event `abc-123`
- `transfer_projector` can also process event `abc-123`
- Both track independently in `processed_events` table

### 2. Replay Support
When rebuilding a projection:
```go
// Option 1: Rebuild from scratch (clear processed events for this projector)
DELETE FROM processed_events WHERE projector_name = 'wallet_projector';
DELETE FROM projection_offsets WHERE projector_name = 'wallet_projector';
// Projector will reprocess all events

// Option 2: Add new projector
// Simply register with a new name - it will process all events independently
```

### 3. At-Most-Once Processing
- Event is marked as processed **before** handler execution
- If handler fails, transaction rolls back (including processed_events insert)
- Next attempt will retry the handler
- Once successful, event is marked processed and won't be retried

### 4. Transaction Safety
All operations happen in a single transaction:
1. Check if processed
2. Mark as processed
3. Execute handler
4. Update offset

If any step fails, entire transaction rolls back.

## Idempotency Service

For domain event handlers (outside projections), use the `IdempotencyService`:

```go
// In internal/shared/infrastructure/persistence/idempotency.go
type IdempotencyService interface {
    MarkEventProcessed(ctx context.Context, tx *sql.Tx, eventID string, projectorName string) error
    IsEventProcessed(ctx context.Context, eventID string, projectorName string) (bool, error)
}

// Usage in custom event handler
func (h *MyEventHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
    // Check if already processed
    processed, err := h.idempotencyService.IsEventProcessed(
        ctx,
        event.EventID().String(),
        "my_event_handler",
    )
    if err != nil {
        return err
    }
    if processed {
        return nil // Skip duplicate
    }

    // Begin transaction
    tx, err := h.db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    defer tx.Rollback()

    // Mark as processed
    err = h.idempotencyService.MarkEventProcessed(
        ctx,
        tx,
        event.EventID().String(),
        "my_event_handler",
    )
    if err != nil {
        return err
    }

    // Process event
    if err := h.processEvent(ctx, tx, event); err != nil {
        return err
    }

    return tx.Commit()
}
```

## Current Implementation Status

✅ **Implemented:**
- Database schema with composite key `(projector_name, event_id)`
- Projection runner with idempotency checking
- Skip logic for already-processed events
- Transaction-safe processing
- IdempotencyService for custom handlers

✅ **Active Projectors Using Idempotency:**
- `user_projector` - Tracks UserCreated events
- `wallet_projector` - Tracks WalletCreated, WalletCredited, WalletDebited
- `friendship_projector` - Tracks FriendshipCreated, FriendshipAccepted, FriendshipRevoked

## Performance Considerations

### Index Strategy
The table has the following indexes:
```sql
-- Composite primary key already provides efficient lookup
PRIMARY KEY (projector_name, event_id)

-- Additional indexes for queries
CREATE INDEX idx_processed_events_event_id ON processed_events(event_id);
CREATE INDEX idx_processed_events_projector_name ON processed_events(projector_name);
CREATE INDEX idx_processed_events_processed_at ON processed_events(processed_at);
```

### Growth Management
The `processed_events` table grows with:
- Number of events in system
- Number of projectors/handlers

**Cleanup Strategy** (future consideration):
- Archive old processed_events records
- Keep only recent history (e.g., last 90 days)
- Requires careful coordination with projection_offsets

## Testing Idempotency

Example test case:

```go
func TestProjectorIdempotency(t *testing.T) {
    // Setup
    runner, db := setupTestRunner(t)
    handler := &TestHandler{}

    runner.Register("test_projector",
        internal.Options{DeduplicateIDs: true},
        internal.Handle("TestEvent", handler.Handle),
    )

    // Create test event
    event := createTestEvent("event-123")

    // First processing
    err := runner.applyOne(ctx, projector, event)
    assert.NoError(t, err)
    assert.Equal(t, 1, handler.CallCount) // Handler called once

    // Second processing (duplicate)
    err = runner.applyOne(ctx, projector, event)
    assert.NoError(t, err)
    assert.Equal(t, 1, handler.CallCount) // Handler NOT called again

    // Verify database state
    var count int
    db.QueryRow(`SELECT COUNT(*) FROM processed_events
                 WHERE projector_name = 'test_projector'
                 AND event_id = $1`, event.EventID).Scan(&count)
    assert.Equal(t, 1, count) // Only one record
}
```

## Architectural Benefits

1. **Independent Projections**: Add new projections without affecting existing ones
2. **Fault Tolerance**: Recover from failures by replaying events
3. **Consistency**: Atomic transaction guarantees prevent partial updates
4. **Scalability**: Each projector tracks its own progress
5. **Debugging**: `processed_events` table provides audit trail

## Migration Path

If upgrading from a system without idempotency tracking:

1. Run migration to create `processed_events` table
2. Enable `DeduplicateIDs: true` on projectors
3. Existing projectors continue from their current offset
4. New events are tracked for idempotency
5. Optional: Backfill `processed_events` for historical events if needed

## References

- Database migrations: `/db/migrations/20251027223635-initial-tables.sql`
- Projection runner: `/internal/projections.go`
- Idempotency service: `/internal/shared/infrastructure/persistence/idempotency.go`
- Implementation progress: `/IMPLEMENTATION_PROGRESS.md` (Phase 5, Task 1)
