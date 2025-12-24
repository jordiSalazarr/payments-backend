# Refactoring Plan: Strict DDD, CQRS, Hexagonal Architecture & Event Sourcing

This document outlines the comprehensive refactoring plan to establish a solid foundation with strict adherence to DDD, CQRS, Hexagonal Architecture, and Event Sourcing patterns.

## Current State Analysis

**33 violations identified across 4 severity levels:**
- **CRITICAL**: 7 violations (must fix immediately)
- **HIGH**: 9 violations (fix in phase 1)
- **MEDIUM**: 10 violations (fix in phase 2)
- **LOW**: 7 violations (polish phase)

---

## Phase 1: Critical Foundation Fixes

### 1.1 Fix CQRS Command/Query Separation

**CRITICAL VIOLATION #1, #2**

**Current State:**
- Commands return domain aggregate data
- API handlers expose command results directly
- Violates CQRS principle: commands should only succeed/fail

**Files to Refactor:**
- `internal/wallets/application/commands/create-wallet.handler.go`
- `internal/users/application/commands/create-user/create-user.command-handler.go`
- `api/accounts_handlers.go`
- `api/users_handlers.go`

**Actions:**
```go
// BEFORE (WRONG)
func (h *Handler) Handle(ctx context.Context, cmd Command) (*Account, error)

// AFTER (CORRECT)
func (h *Handler) Handle(ctx context.Context, cmd Command) error
```

**API Response Pattern:**
```go
// BEFORE (WRONG)
account, err := handler.Handle(ctx, cmd)
c.JSON(201, gin.H{"account_id": account.Id})

// AFTER (CORRECT)
err := handler.Handle(ctx, cmd)
if err != nil { return }
c.JSON(202, gin.H{"message": "Command accepted"})
// Client should query read model separately if needed
```

**Completion Criteria:**
- [ ] All command handlers return only `error`
- [ ] API handlers return 202 Accepted for async commands
- [ ] Clients query read models separately for data

---

### 1.2 Fix Event Sourcing in Domain Aggregates

**CRITICAL VIOLATION #6, #7**

**Current State:**
- `FriendShip.Accept()` and `Revoke()` mutate state without events
- `Transfer.record()` doesn't call `Apply()`
- State changes bypass event sourcing

**Files to Refactor:**
- `internal/users/domain/friendship.entity.go`
- `internal/transfers/domain/transfer.entity.go`

**Actions:**

**FriendShip Entity:**
```go
// BEFORE (WRONG)
func (f *FriendShip) Accept() {
    f.Status = FriendShipStatusAccepted // Direct mutation
}

// AFTER (CORRECT)
func (f *FriendShip) Accept() error {
    event := FriendShipAccepted{
        ID:        f.ID,
        AcceptedAt: time.Now(),
    }
    f.record(event)
    return nil
}

func (f *FriendShip) Apply(event types.Event) {
    switch e := event.(type) {
    case *FriendShipAccepted:
        f.Status = FriendShipStatusAccepted
    case *FriendShipRevoked:
        f.Status = FriendShipStatusRevoked
    // ...
    }
}
```

**Transfer Entity:**
```go
// BEFORE (WRONG)
func (t *Transfer) record(event types.Event) {
    t.Changes = append(t.Changes, event)
    // Missing Apply() call
}

// AFTER (CORRECT)
func (t *Transfer) record(event types.Event) {
    t.Changes = append(t.Changes, event)
    t.Apply(event) // Rebuild state from event
}
```

**Completion Criteria:**
- [ ] All state mutations go through events
- [ ] `record()` calls `Apply()` in all aggregates
- [ ] No direct field assignments outside constructors
- [ ] New events: `FriendShipAccepted`, `FriendShipRevoked`

---

### 1.3 Separate Read Models from Domain Aggregates

**CRITICAL VIOLATION #5, MEDIUM VIOLATION #24**

**Current State:**
- Queries return domain entities instead of DTOs
- Query handlers use domain repositories instead of read repositories
- CQRS read/write separation violated

**Files to Create/Refactor:**
- Create: `internal/users/application/queries/dto/user.dto.go`
- Create: `internal/wallets/application/queries/dto/account.dto.go`
- Refactor: All query handlers

**Actions:**

**Create Read Model DTOs:**
```go
// internal/users/application/queries/dto/user.dto.go
package dto

type UserDTO struct {
    ID       string `json:"id"`
    Name     string `json:"name"`
    Mail     string `json:"mail"`
    CreateAt string `json:"created_at"`
}

// internal/wallets/application/queries/dto/account.dto.go
package dto

type AccountDTO struct {
    ID       string `json:"id"`
    UserID   string `json:"user_id"`
    Balance  int    `json:"balance"`
    Currency string `json:"currency"`
    Status   string `json:"status"`
}
```

**Create Read Repositories:**
```go
// internal/users/application/queries/repositories/user-read.repository.go
package repositories

type UserReadRepository interface {
    GetByEmail(ctx context.Context, email string) (*dto.UserDTO, error)
    GetByID(ctx context.Context, id string) (*dto.UserDTO, error)
}

// Implementation in infra layer
// internal/users/infra/postgres/user-read.repository.go
```

**Refactor Query Handlers:**
```go
// BEFORE (WRONG)
func (h *GetUserHandler) Handle(ctx context.Context, query GetUserQuery) (*usersdomain.User, error) {
    return h.usersRepository.GetUserByEmail(query.Mail) // Domain repo
}

// AFTER (CORRECT)
func (h *GetUserHandler) Handle(ctx context.Context, query GetUserQuery) (*dto.UserDTO, error) {
    return h.userReadRepository.GetByEmail(ctx, query.Mail) // Read repo
}
```

**Completion Criteria:**
- [ ] DTOs created for all read models
- [ ] Read repositories created and implemented
- [ ] Query handlers use read repositories
- [ ] Domain repositories only used in command handlers
- [ ] API handlers return DTOs, never domain entities

---

### 1.4 Move Business Logic to Domain Layer

**CRITICAL VIOLATION #3**

**Current State:**
- Transfer orchestration logic lives in command handler
- Multi-aggregate coordination outside domain
- No domain service for complex operations

**Files to Create/Refactor:**
- Create: `internal/transfers/domain/transfer.service.go`
- Refactor: `internal/transfers/application/commands/create-transfer.handler.go`

**Actions:**

**Create Domain Service:**
```go
// internal/transfers/domain/transfer.service.go
package domain

type TransferService struct {
    accountLoader AccountLoader // Port for loading accounts
}

type AccountLoader interface {
    Load(ctx context.Context, accountID string) (*wallets.Account, error)
}

func (s *TransferService) CreateTransfer(
    ctx context.Context,
    transfer *Transfer,
    sourceAccountID string,
    destAccountID string,
) (*wallets.Account, *wallets.Account, error) {
    // Load accounts
    srcAcc, err := s.accountLoader.Load(ctx, sourceAccountID)
    if err != nil {
        return nil, nil, err
    }

    dstAcc, err := s.accountLoader.Load(ctx, destAccountID)
    if err != nil {
        return nil, nil, err
    }

    // Domain validation
    if err := transfer.ValidateTransfer(srcAcc, dstAcc); err != nil {
        return nil, nil, err
    }

    // Execute transfer
    if err := srcAcc.Debit(transfer.Amount, transfer.Currency, transfer.Id); err != nil {
        return nil, nil, err
    }

    if err := dstAcc.Credit(transfer.Amount, transfer.Currency, transfer.Id); err != nil {
        // This is problematic - need saga pattern
        return nil, nil, err
    }

    return srcAcc, dstAcc, nil
}
```

**Refactor Command Handler:**
```go
// AFTER (CORRECT)
func (h *CreateTransferCommandHandler) Handle(ctx context.Context, cmd CreateTransferCommand) error {
    // Create transfer aggregate
    transfer, err := transfers.NewTransfer(...)

    // Use domain service for complex operation
    srcAcc, dstAcc, err := h.transferService.CreateTransfer(
        ctx, transfer, cmd.FromWalletId, cmd.ToWalletId,
    )
    if err != nil {
        return err
    }

    // Persist events (need distributed transaction - see Phase 1.5)
    return h.persistTransfer(ctx, transfer, srcAcc, dstAcc)
}
```

**Completion Criteria:**
- [ ] TransferService created with business logic
- [ ] Command handler only orchestrates
- [ ] Domain service implements transfer rules
- [ ] Validation logic in domain layer

---

### 1.5 Implement Proper Unit of Work & Distributed Transactions

**HIGH VIOLATION #8, #13, #14**

**Current State:**
- MockUnitOfWork used in production
- Multiple event stream appends without transaction coordination
- Transfer operations can fail partially (inconsistent state)

**Files to Create/Refactor:**
- Create: `internal/shared/infrastructure/postgresql/uow.go`
- Create: `internal/shared/infrastructure/eventstore/batch-appender.go`
- Refactor: `internal/database.go`
- Refactor: All command handlers using UoW

**Actions:**

**Implement Real UnitOfWork:**
```go
// internal/shared/infrastructure/postgresql/uow.go
package postgresql

import (
    "context"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

type UnitOfWork struct {
    pool *pgxpool.Pool
}

func NewUnitOfWork(pool *pgxpool.Pool) *UnitOfWork {
    return &UnitOfWork{pool: pool}
}

func (uow *UnitOfWork) Begin(ctx context.Context) (*Transaction, error) {
    tx, err := uow.pool.Begin(ctx)
    if err != nil {
        return nil, err
    }
    return &Transaction{tx: tx}, nil
}

type Transaction struct {
    tx pgx.Tx
}

func (t *Transaction) Commit(ctx context.Context) error {
    return t.tx.Commit(ctx)
}

func (t *Transaction) Rollback(ctx context.Context) error {
    return t.tx.Rollback(ctx)
}

func (t *Transaction) Tx() pgx.Tx {
    return t.tx
}
```

**Implement Batch Event Appender:**
```go
// internal/shared/infrastructure/eventstore/batch-appender.go
package eventstore

import (
    "context"
    "fmt"
)

type BatchAppender struct {
    eventStore EventStore
}

type StreamEvents struct {
    StreamID string
    Events   []types.Event
}

func (b *BatchAppender) AppendBatch(ctx context.Context, streams []StreamEvents) error {
    // For now, append sequentially
    // TODO: Implement atomic batch append in KurrentDB
    for _, stream := range streams {
        if err := b.eventStore.Append(ctx, stream.StreamID, stream.Events); err != nil {
            // Rollback needed - this is complex with event stores
            return fmt.Errorf("failed to append to stream %s: %w", stream.StreamID, err)
        }
    }
    return nil
}
```

**Update Transfer Handler:**
```go
func (h *CreateTransferCommandHandler) Handle(ctx context.Context, cmd CreateTransferCommand) error {
    // Start UoW
    tx, err := h.uow.Begin(ctx)
    if err != nil {
        return err
    }
    defer tx.Rollback(ctx)

    // Execute business logic
    transfer, srcAcc, dstAcc, err := h.transferService.CreateTransfer(...)
    if err != nil {
        return err
    }

    // Batch append all events
    batch := []eventstore.StreamEvents{
        {StreamID: fmt.Sprintf("transfer:%s", transfer.Id), Events: transfer.PullChanges()},
        {StreamID: fmt.Sprintf("account:%s", cmd.FromWalletId), Events: srcAcc.PullChanges()},
        {StreamID: fmt.Sprintf("account:%s", cmd.ToWalletId), Events: dstAcc.PullChanges()},
    }

    if err := h.batchAppender.AppendBatch(ctx, batch); err != nil {
        return err
    }

    // Commit
    return tx.Commit(ctx)
}
```

**Completion Criteria:**
- [ ] Real UnitOfWork implementation with pgx
- [ ] BatchAppender for atomic multi-stream operations
- [ ] All command handlers use real transactions
- [ ] Rollback on any failure
- [ ] Remove MockUnitOfWork

---

### 1.6 Fix Repository Pattern Violations

**CRITICAL VIOLATION #4, HIGH VIOLATION #11**

**Current State:**
- Commands mutate read models for validation
- Repository constructs domain entities from read models
- Write model polluted with read concerns

**Files to Refactor:**
- `internal/users/application/commands/create-user/create-user.command-handler.go`
- `internal/users/infra/postgres/users.repository.go`
- `internal/wallets/infra/postgres/wallets.postgres.go`

**Actions:**

**Remove Read Model Mutation in Commands:**
```go
// BEFORE (WRONG)
func (h *CreateUserHandler) Handle(ctx context.Context, cmd CreateUserCommand) error {
    err := h.usersRepository.RegisterUniqueMail(cmd.Mail) // Mutating read model

    user, err := usersdomain.NewUser(...)
    // ...
}

// AFTER (CORRECT)
func (h *CreateUserHandler) Handle(ctx context.Context, cmd CreateUserCommand) error {
    // Check uniqueness via read repository
    exists, err := h.userReadRepository.ExistsByEmail(ctx, cmd.Mail)
    if err != nil {
        return err
    }
    if exists {
        return errors.New("email already exists")
    }

    user, err := usersdomain.NewUser(...)
    // ... persist events

    // Projection will update read model asynchronously
}
```

**Separate Domain Repository from Read Repository:**
```go
// internal/wallets/domain/wallets.repository.go
package domain

// Domain repository only deals with event streams
type AccountRepository interface {
    Save(ctx context.Context, account *Account) error
    Load(ctx context.Context, accountID string) (*Account, error)
}

// internal/wallets/infra/eventstore/account.repository.go
package eventstore

type AccountEventStoreRepository struct {
    eventStore eventstore.EventStore
}

func (r *AccountEventStoreRepository) Load(ctx context.Context, accountID string) (*wallets.Account, error) {
    streamID := fmt.Sprintf("account:%s", accountID)
    events, err := r.eventStore.Load(ctx, streamID)
    if err != nil {
        return nil, err
    }

    // Reconstruct from events
    account := &wallets.Account{}
    for _, event := range events {
        account.Apply(event)
    }

    return account, nil
}

func (r *AccountEventStoreRepository) Save(ctx context.Context, account *wallets.Account) error {
    streamID := fmt.Sprintf("account:%s", account.ID())
    events := account.PullChanges()
    return r.eventStore.Append(ctx, streamID, events)
}
```

**Completion Criteria:**
- [ ] Domain repositories only deal with event streams
- [ ] Read repositories query projection tables
- [ ] No read model mutations in commands
- [ ] Uniqueness checks via read repositories
- [ ] Projections handle read model updates

---

## Phase 2: High Priority Fixes

### 2.1 Add Event Versioning

**HIGH VIOLATION #15**

**Files to Refactor:**
- All event definitions in `internal/*/domain/*.events.go`
- `internal/events/types/event.go`

**Actions:**

**Update Event Interface:**
```go
// internal/events/types/event.go
package types

type Event interface {
    EventName() string
    EventVersion() int // NEW
    AggregateID() string
}
```

**Update All Events:**
```go
// Example: internal/wallets/domain/account.events.go
type AccountCreated struct {
    Version      int    `json:"version"`      // NEW
    Id           string `json:"id"`
    UserId       string `json:"user_id"`
    InitialBalance Money  `json:"initial_balance"`
    // ...
}

func (e *AccountCreated) EventVersion() int {
    return 1 // Start at version 1
}

// When schema changes in future:
type AccountCreatedV2 struct {
    Version      int    `json:"version"`
    // New schema
}

func (e *AccountCreatedV2) EventVersion() int {
    return 2
}
```

**Update Event Registry:**
```go
// Support versioned event names
Register("account.created.v1", func() types.Event { return &AccountCreated{} })
Register("account.created.v2", func() types.Event { return &AccountCreatedV2{} })
```

**Completion Criteria:**
- [ ] All events have version field
- [ ] EventVersion() method implemented
- [ ] Event registry supports versions
- [ ] Upcasting strategy documented

---

### 2.2 Make Domain Aggregates Immutable

**MEDIUM VIOLATION #17**

**Files to Refactor:**
- All domain entities

**Actions:**

**Privatize Fields:**
```go
// BEFORE (WRONG)
type User struct {
    ID        string
    Name      string
    Mail      string
    Password  string
}

// AFTER (CORRECT)
type User struct {
    id        string // private
    name      string // private
    mail      string // private
    password  string // private
    changes   []types.Event
}

// Accessor methods (no setters)
func (u *User) ID() string { return u.id }
func (u *User) Name() string { return u.name }
func (u *User) Mail() string { return u.mail }

// State changes only through events
func (u *User) ChangeEmail(newEmail string) error {
    // Validation
    if newEmail == "" {
        return errors.New("email cannot be empty")
    }

    event := UserEmailChanged{
        ID:       u.id,
        NewEmail: newEmail,
        ChangedAt: time.Now(),
    }

    u.record(event)
    return nil
}

func (u *User) Apply(event types.Event) {
    switch e := event.(type) {
    case *UserCreated:
        u.id = e.ID
        u.name = e.Name
        u.mail = e.Mail
        u.password = e.Password
    case *UserEmailChanged:
        u.mail = e.NewEmail
    }
}
```

**Completion Criteria:**
- [ ] All aggregate fields are private
- [ ] Accessor methods for reading state
- [ ] No public setters
- [ ] State changes only via events

---

### 2.3 Implement Proper Error Handling in Apply()

**MEDIUM VIOLATION #18, #22**

**Files to Refactor:**
- All `Apply()` methods in domain entities

**Actions:**

**Update Event Interface:**
```go
type Aggregate interface {
    Apply(event types.Event) error // Return error instead of void
    PullChanges() []types.Event
}
```

**Refactor Apply Methods:**
```go
// BEFORE (WRONG)
func (t *Transfer) Apply(e types.Event) {
    switch event := e.(type) {
    case *TransferCreated:
        // ...
    default:
        fmt.Printf("unknown event: %s", e.EventName()) // Silent failure
    }
}

// AFTER (CORRECT)
func (t *Transfer) Apply(e types.Event) error {
    switch event := e.(type) {
    case *TransferCreated:
        t.id = event.ID
        t.amount = event.Amount
        // ...
        return nil
    case *TransferCompleted:
        t.status = TransferStatusCompleted
        return nil
    default:
        return fmt.Errorf("unknown event type for Transfer: %s", e.EventName())
    }
}
```

**Update Event Store Load:**
```go
func (r *Repository) Load(ctx context.Context, aggregateID string) (*Transfer, error) {
    events, err := r.eventStore.Load(ctx, streamID)
    if err != nil {
        return nil, err
    }

    transfer := &Transfer{}
    for _, event := range events {
        if err := transfer.Apply(event); err != nil {
            return nil, fmt.Errorf("failed to apply event: %w", err)
        }
    }

    return transfer, nil
}
```

**Completion Criteria:**
- [ ] All Apply() methods return errors
- [ ] Unknown events cause errors, not silent failures
- [ ] Event loading handles Apply() errors
- [ ] Type-safe event handling

---

### 2.4 Fix PullChanges() Pattern

**MEDIUM VIOLATION #23**

**Files to Refactor:**
- All aggregate entities

**Actions:**

```go
// BEFORE (WRONG)
func (a *Account) PullChanges() []types.Event {
    return a.changes // Doesn't clear
}

// AFTER (CORRECT)
func (a *Account) PullChanges() []types.Event {
    changes := a.changes
    a.changes = []types.Event{} // Clear after pulling
    return changes
}
```

**Completion Criteria:**
- [ ] All PullChanges() implementations clear the changes slice
- [ ] Prevents duplicate event processing
- [ ] Consistent across all aggregates

---

### 2.5 Add Command Idempotency

**MEDIUM VIOLATION #20**

**Files to Create:**
- `internal/shared/application/idempotency/tracker.go`
- `db/migrations/XXX_create_idempotency_table.sql`

**Actions:**

**Create Idempotency Tracker:**
```go
// internal/shared/application/idempotency/tracker.go
package idempotency

type Tracker interface {
    Check(ctx context.Context, idempotencyKey string) (bool, error)
    Record(ctx context.Context, idempotencyKey string, result interface{}) error
    Get(ctx context.Context, idempotencyKey string) (interface{}, error)
}

type PostgresTracker struct {
    db *pgxpool.Pool
}

func (t *PostgresTracker) Check(ctx context.Context, key string) (bool, error) {
    var exists bool
    err := t.db.QueryRow(ctx,
        "SELECT EXISTS(SELECT 1 FROM idempotency_keys WHERE key = $1)",
        key,
    ).Scan(&exists)
    return exists, err
}
```

**Update Commands:**
```go
type CreateUserCommand struct {
    IdempotencyKey string // NEW
    Name           string
    Mail           string
    Password       string
}
```

**Update Handlers:**
```go
func (h *CreateUserHandler) Handle(ctx context.Context, cmd CreateUserCommand) error {
    // Check idempotency
    exists, err := h.idempotency.Check(ctx, cmd.IdempotencyKey)
    if err != nil {
        return err
    }
    if exists {
        return nil // Already processed
    }

    // Execute command
    user, err := usersdomain.NewUser(...)
    // ...

    // Record idempotency
    return h.idempotency.Record(ctx, cmd.IdempotencyKey, user.ID())
}
```

**Completion Criteria:**
- [ ] Idempotency table created
- [ ] IdempotencyTracker implemented
- [ ] All commands have idempotency keys
- [ ] Handlers check before processing
- [ ] API generates idempotency keys

---

## Phase 3: Medium Priority Improvements

### 3.1 Create Stream Naming Constants

**LOW VIOLATION #32**

**Files to Create:**
- `internal/shared/domain/streams/naming.go`

**Actions:**

```go
// internal/shared/domain/streams/naming.go
package streams

import "fmt"

const (
    UserStreamPrefix       = "user"
    AccountStreamPrefix    = "account"
    TransferStreamPrefix   = "transfer"
    FriendshipStreamPrefix = "friendship"
)

func UserStream(userID string) string {
    return fmt.Sprintf("%s:%s", UserStreamPrefix, userID)
}

func AccountStream(accountID string) string {
    return fmt.Sprintf("%s:%s", AccountStreamPrefix, accountID)
}

func TransferStream(transferID string) string {
    return fmt.Sprintf("%s:%s", TransferStreamPrefix, transferID)
}

func FriendshipStream(userID1, userID2 string) string {
    // Ensure consistent ordering
    if userID1 < userID2 {
        return fmt.Sprintf("%s-%s-%s", FriendshipStreamPrefix, userID1, userID2)
    }
    return fmt.Sprintf("%s-%s-%s", FriendshipStreamPrefix, userID2, userID1)
}
```

**Completion Criteria:**
- [ ] Stream naming centralized
- [ ] All handlers use constants
- [ ] No hardcoded stream prefixes

---

### 3.2 Fix Typos and Naming Issues

**LOW VIOLATIONS #28, #29, #30, #31**

**Files to Rename:**
- `internal/users/domain/users.enity.go` → `users.entity.go`

**Code Fixes:**
```go
// Fix class name
CreateAccountCommandHanlder → CreateAccountCommandHandler

// Fix variable names
trasnferStrwamId → transferStreamId
UserCreatedeventName → UserCreatedEventName

// Fix method name
RollbAck → Rollback
```

**Completion Criteria:**
- [ ] All typos fixed
- [ ] Consistent naming conventions
- [ ] Files renamed correctly

---

### 3.3 Implement Aggregate Invariant Validation

**MEDIUM VIOLATION #26**

**Files to Refactor:**
- All aggregate factory methods (NewUser, NewAccount, NewTransfer, etc.)

**Actions:**

```go
// BEFORE (WRONG)
func NewTransfer(...) (*Transfer, error) {
    t := &Transfer{
        Id:           uuid.New().String(),
        FromWalletId: fromWalletId,
        ToWalletId:   toWalletId,
        // ...
    }

    event := TransferCreated{...}
    t.record(event)
    return t, nil
}

// AFTER (CORRECT)
func NewTransfer(...) (*Transfer, error) {
    // Validate invariants FIRST
    if fromWalletId == toWalletId {
        return nil, errors.New("cannot transfer to same wallet")
    }

    if amount.Amount <= 0 {
        return nil, errors.New("amount must be positive")
    }

    if !isValidCategory(category) {
        return nil, errors.New("invalid category")
    }

    // Then create aggregate
    t := &Transfer{...}
    event := TransferCreated{...}
    t.record(event)
    return t, nil
}
```

**Completion Criteria:**
- [ ] All factory methods validate invariants
- [ ] Validation before event creation
- [ ] Clear error messages
- [ ] Domain rules enforced at creation

---

## Phase 4: Polish and Optimization

### 4.1 Add Context Cancellation to Queries

**HIGH VIOLATION #12**

**Files to Refactor:**
- All query handlers missing context

**Actions:**

```go
// BEFORE
func (h *Handler) Handle(query Query) (Result, error)

// AFTER
func (h *Handler) Handle(ctx context.Context, query Query) (Result, error)
```

**Completion Criteria:**
- [ ] All handlers accept context
- [ ] Timeouts respected
- [ ] Cancellation propagated

---

### 4.2 Improve EventStore Interface Consistency

**HIGH VIOLATION #10, #16**

**Files to Refactor:**
- `internal/events/events.go`
- `internal/shared/infrastructure/eventstore/in-memory/events.memory.go`
- `internal/shared/infrastructure/eventstore/kurrent/kurrent.service.go`

**Actions:**

**Standardize Interface:**
```go
type EventStore interface {
    Append(ctx context.Context, streamID string, events []types.Event) error
    AppendNewStream(ctx context.Context, streamID string, events []types.Event) error
    Load(ctx context.Context, streamID string) ([]types.Event, error)
}
```

**Update In-Memory Implementation:**
```go
func (s *InMemoryEventStore) Load(ctx context.Context, streamID string) ([]types.Event, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()

    events, exists := s.streams[streamID]
    if !exists {
        return nil, fmt.Errorf("stream not found: %s", streamID)
    }

    return events, nil
}
```

**Completion Criteria:**
- [ ] Interface consistent across implementations
- [ ] Context parameter everywhere
- [ ] Proper error returns
- [ ] AppendNewStream in all implementations

---

## Testing Strategy

### Architecture Tests

Create `internal/tests/architecture/` with:

```go
// dependency_test.go
func TestDomainDoesNotDependOnInfrastructure(t *testing.T) {
    // Use go-archtest or similar
}

func TestApplicationDoesNotDependOnAPI(t *testing.T) {}

// event_sourcing_test.go
func TestAllAggregatesHaveApplyMethod(t *testing.T) {}

func TestAllAggregatesPullChanges(t *testing.T) {}

// cqrs_test.go
func TestCommandHandlersReturnOnlyErrors(t *testing.T) {}

func TestQueryHandlersDontModifyState(t *testing.T) {}
```

---

## Migration Path

### Recommended Order

1. **Week 1: Critical CQRS Fixes**
   - [ ] 1.1 Command/Query separation
   - [ ] 1.2 Event sourcing in aggregates
   - [ ] 1.6 Repository pattern fixes

2. **Week 2: Domain Layer**
   - [ ] 1.3 Read model separation
   - [ ] 1.4 Business logic to domain
   - [ ] 2.2 Immutable aggregates

3. **Week 3: Infrastructure**
   - [ ] 1.5 UnitOfWork & transactions
   - [ ] 2.1 Event versioning
   - [ ] 4.2 EventStore consistency

4. **Week 4: Reliability**
   - [ ] 2.3 Error handling
   - [ ] 2.4 PullChanges fixes
   - [ ] 2.5 Idempotency

5. **Week 5: Polish**
   - [ ] 3.1 Stream naming
   - [ ] 3.2 Typos
   - [ ] 3.3 Invariant validation
   - [ ] 4.1 Context cancellation

6. **Week 6: Testing**
   - [ ] Architecture tests
   - [ ] Integration tests
   - [ ] Documentation

---

## Success Metrics

- [ ] Zero CQRS violations (commands return void, queries don't mutate)
- [ ] All state changes via events
- [ ] Domain layer has no infrastructure dependencies
- [ ] All aggregates are immutable
- [ ] Event versioning in place
- [ ] Distributed transactions working
- [ ] Idempotency implemented
- [ ] 100% test coverage on architecture rules
- [ ] Documentation updated

---

## Next Steps

1. Review this plan
2. Prioritize phases based on business needs
3. Start with Phase 1.1 (CQRS fixes)
4. Create feature branches for each major refactor
5. Write tests before refactoring
6. Refactor incrementally
7. Deploy to staging after each phase
