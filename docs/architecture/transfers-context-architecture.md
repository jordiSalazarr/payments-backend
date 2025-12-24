# Transfers Context Architecture

## Overview

This document describes the architecture of the Transfers bounded context following DDD + Vertical Slice Architecture principles.

## Context Boundaries

```
┌─────────────────────────────────────────────────────────────────┐
│                     Transfers Context                            │
│                                                                   │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │                    Domain Layer                             │ │
│  │                                                              │ │
│  │  ┌──────────────────┐      ┌──────────────────┐           │ │
│  │  │  Transfer        │      │  TransferService │           │ │
│  │  │  (Aggregate)     │◄─────│  (Domain Service)│           │ │
│  │  │                  │      │                  │           │ │
│  │  │ - Complete()     │      │ - ExecuteTransfer()         │ │
│  │  │ - Fail()         │      │                  │           │ │
│  │  └──────────────────┘      └──────────────────┘           │ │
│  │         ▲                           │                      │ │
│  │         │                           │                      │ │
│  │         │                           ▼                      │ │
│  │  ┌──────┴──────┐          ┌────────────────┐             │ │
│  │  │Value Objects│          │ WalletService  │             │ │
│  │  │- Category   │          │ (from Wallets) │             │ │
│  │  │- Status     │          └────────────────┘             │ │
│  │  │- Direction  │                  │                      │ │
│  │  └─────────────┘                  │                      │ │
│  └────────────────────────────────────┼──────────────────────┘ │
│                                       │                         │
│  ┌────────────────────────────────────┼──────────────────────┐ │
│  │              Application Layer     │                       │ │
│  │                                    ▼                       │ │
│  │  ┌─────────────────────────────────────────────────────┐ │ │
│  │  │         Features (Vertical Slices)                   │ │ │
│  │  │                                                       │ │ │
│  │  │  ┌──────────────────┐    ┌─────────────────────┐   │ │ │
│  │  │  │ CreateTransfer   │    │ TransferReadModel   │   │ │ │
│  │  │  │                  │    │ (Projection)        │   │ │ │
│  │  │  │ - Command        │    │                     │   │ │ │
│  │  │  │ - Handler        │    │ - Projector         │   │ │ │
│  │  │  │ - Validation     │    │ - Model             │   │ │ │
│  │  │  └──────────────────┘    └─────────────────────┘   │ │ │
│  │  │                                                       │ │ │
│  │  └─────────────────────────────────────────────────────┘ │ │
│  └──────────────────────────────────────────────────────────┘ │
│                                                                 │
│  ┌──────────────────────────────────────────────────────────┐ │
│  │           Infrastructure Layer                            │ │
│  │                                                            │ │
│  │  ┌────────────────────┐    ┌──────────────────────┐     │ │
│  │  │ TransferRepository │    │ TransferReadRepository│    │ │
│  │  │ (EventStore)       │    │ (PostgreSQL)         │     │ │
│  │  └────────────────────┘    └──────────────────────┘     │ │
│  └──────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

## Transfer Aggregate Lifecycle

```
┌──────────────┐
│              │
│   CREATED    │◄─── NewTransfer()
│              │
└──────┬───────┘
       │
       │ ExecuteTransfer()
       │
       ▼
┌──────────────┐
│              │
│   PENDING    │
│              │
└──────┬───────┘
       │
       ├──────────┐
       │          │
       ▼          ▼
┌──────────┐ ┌──────────┐
│          │ │          │
│COMPLETED │ │  FAILED  │
│          │ │          │
└──────────┘ └──────────┘
```

## Command Flow: CreateTransfer

```
HTTP Request
    │
    ▼
┌─────────────────────┐
│  HTTP Handler       │
│  (Thin adapter)     │
└──────────┬──────────┘
           │
           │ CreateTransferCommand
           ▼
┌─────────────────────┐
│  CreateTransfer     │
│  Handler            │
│  (Orchestration)    │
└──────────┬──────────┘
           │
           │ 1. Validate command
           │ 2. Create value objects
           │ 3. Create Transfer aggregate
           │
           ▼
┌─────────────────────┐
│  Transfer           │
│  Aggregate          │
│  (Domain Logic)     │
└──────────┬──────────┘
           │
           │ RecordChange(TransferCreated)
           │
           ▼
┌─────────────────────┐
│  TransferService    │
│  (Domain Service)   │
└──────────┬──────────┘
           │
           │ ExecuteTransfer()
           │
           ▼
┌─────────────────────┐
│  WalletService      │
│  (Wallets Context)  │
└──────────┬──────────┘
           │
           │ TransferBetweenWallets()
           │
           ├─────────────┬─────────────┐
           │             │             │
           ▼             ▼             ▼
    ┌─────────┐   ┌─────────┐   ┌─────────┐
    │ Debit   │   │ Credit  │   │ Save    │
    │ Source  │   │ Dest    │   │ Events  │
    └─────────┘   └─────────┘   └─────────┘
           │
           │
           ▼
┌─────────────────────┐
│  Transfer.Complete()│
│  or Transfer.Fail() │
└──────────┬──────────┘
           │
           │ RecordChange(TransferCompleted)
           │
           ▼
┌─────────────────────┐
│  EventStore         │
│  Append Events      │
└─────────────────────┘
           │
           │ Events Published
           ▼
┌─────────────────────┐
│  TransferReadModel  │
│  Projector          │
└──────────┬──────────┘
           │
           │ Update Projection
           ▼
┌─────────────────────┐
│  PostgreSQL         │
│  transfers_read     │
└─────────────────────┘
```

## Integration Pattern: Domain Service

```
┌──────────────────────────────────────┐
│       Transfers Context              │
│                                      │
│   ┌────────────────────────┐        │
│   │  TransferService       │        │
│   │                        │        │
│   │  ExecuteTransfer()     │        │
│   └───────────┬────────────┘        │
│               │                     │
│               │ calls               │
│               ▼                     │
└───────────────┼─────────────────────┘
                │
                │ Integration Point
                │ (via interface)
                │
┌───────────────▼─────────────────────┐
│       Wallets Context                │
│                                      │
│   ┌────────────────────────┐        │
│   │  WalletService         │        │
│   │                        │        │
│   │  TransferBetweenWallets() │    │
│   └────────────────────────┘        │
│                                      │
└──────────────────────────────────────┘
```

**Advantages**:
- Strong consistency (atomic operations)
- Clear transaction boundaries
- Business logic in domain services

**Trade-offs**:
- Tighter coupling between contexts
- Both contexts must be available
- Needs transaction support

## Event Flow: Projection

```
┌──────────────────┐
│  EventStore      │
│                  │
│  Events:         │
│  - transfer.created   │
│  - transfer.completed │
│  - transfer.failed    │
└────────┬─────────┘
         │
         │ Subscription
         │
         ▼
┌────────────────────────┐
│  Projection Runner     │
│                        │
│  (Infrastructure)      │
└────────┬───────────────┘
         │
         │ Dispatch events
         │
         ▼
┌────────────────────────┐
│  TransferReadModel     │
│  Projector             │
│                        │
│  Handle(event)         │
└────────┬───────────────┘
         │
         ├─────────────────┬─────────────────┐
         │                 │                 │
         ▼                 ▼                 ▼
    ┌─────────┐      ┌─────────┐      ┌─────────┐
    │ INSERT  │      │ UPDATE  │      │ UPDATE  │
    │ (created)│      │(completed)│    │ (failed)│
    └─────────┘      └─────────┘      └─────────┘
         │                 │                 │
         └─────────────────┴─────────────────┘
                           │
                           ▼
                  ┌────────────────┐
                  │  PostgreSQL    │
                  │ transfers_read │
                  └────────────────┘
```

## CQRS Separation

```
┌─────────────── WRITE SIDE ───────────────┐
│                                           │
│  ┌───────────────────────────────────┐   │
│  │  Transfer Aggregate               │   │
│  │  (Event-Sourced)                  │   │
│  └──────────────┬────────────────────┘   │
│                 │                         │
│                 │ Events                  │
│                 ▼                         │
│  ┌───────────────────────────────────┐   │
│  │  EventStore                       │   │
│  │  (KurrentDB)                      │   │
│  └───────────────────────────────────┘   │
│                                           │
└───────────────────────────────────────────┘
                  │
                  │ Events
                  │
┌─────────────────▼─── READ SIDE ──────────┐
│                                           │
│  ┌───────────────────────────────────┐   │
│  │  TransferReadModel Projector      │   │
│  │  (Event Handler)                  │   │
│  └──────────────┬────────────────────┘   │
│                 │                         │
│                 │ Updates                 │
│                 ▼                         │
│  ┌───────────────────────────────────┐   │
│  │  transfers_read Table             │   │
│  │  (PostgreSQL)                     │   │
│  │                                   │   │
│  │  - Optimized for queries          │   │
│  │  - Denormalized                   │   │
│  │  - Indexed                        │   │
│  └───────────────────────────────────┘   │
│                                           │
└───────────────────────────────────────────┘
```

## Vertical Slice: CreateTransfer

```
features/createtransfer/
│
├─ Command ──────────────────┐
│  (Request DTO)              │
│                             │
├─ Handler ───────────────────┤
│  (Orchestration)            │  Complete Vertical Slice
│  - Validates                │  Everything for this use case
│  - Creates aggregate        │  in one place
│  - Calls domain service     │
│                             │
└─ Validation ────────────────┘
   (Feature-specific)
```

## Domain Model

### Transfer Aggregate

```go
type Transfer struct {
    // Private fields (encapsulation)
    id           string
    name         string
    description  string
    category     Category    // Value object
    amount       Money       // Shared kernel
    fromWalletID string
    toWalletID   string
    status       Status      // Value object
    direction    Direction   // Value object
    createdAt    time.Time
    completedAt  *time.Time

    // Methods (behavior)
    Complete() error
    Fail(reason string) error
}
```

### Value Objects

```
┌─────────────┐  ┌─────────────┐  ┌─────────────┐
│  Category   │  │   Status    │  │  Direction  │
├─────────────┤  ├─────────────┤  ├─────────────┤
│ - FOOD      │  │ - CREATED   │  │ - INCOME    │
│ - HOUSE     │  │ - PENDING   │  │ - EXPENSE   │
│ - SUPERMARKET│ │ - COMPLETED │  │             │
│ - ANIMALS   │  │ - FAILED    │  │             │
│ - LEISURE   │  │             │  │             │
└─────────────┘  └─────────────┘  └─────────────┘
```

## Repository Pattern

### Write Repository (Event-Sourced)

```
TransferRepository
    │
    ├─ Save(transfer)
    │   └─ Append events to EventStore
    │      (stream: "transfer:{id}")
    │
    └─ Load(transferID)
        └─ Load events from EventStore
           └─ Reconstruct aggregate via Apply()
```

### Read Repository (Query-Optimized)

```
TransferReadRepository
    │
    ├─ Insert(model)
    │   └─ INSERT INTO transfers_read
    │
    ├─ Update(transferID, updateFn)
    │   └─ UPDATE transfers_read
    │
    ├─ GetByID(transferID)
    │   └─ SELECT FROM transfers_read WHERE id = ?
    │
    └─ GetByWallet(walletID)
        └─ SELECT FROM transfers_read
           WHERE from_wallet_id = ? OR to_wallet_id = ?
           ORDER BY created_at DESC
```

## Key Design Principles

### 1. Encapsulation
- Private aggregate fields
- Public getters only
- Behavior in methods

### 2. Single Responsibility
- Aggregate: Business rules and state
- Service: Cross-aggregate coordination
- Handler: Orchestration
- Projector: Read model updates

### 3. Dependency Inversion
- Domain depends on abstractions (interfaces)
- Infrastructure implements interfaces
- Dependencies point inward

### 4. CQRS
- Separate write model (aggregate)
- Separate read model (projection)
- Optimized for different purposes

### 5. Event Sourcing
- Events as source of truth
- Aggregates reconstructed from events
- Full audit trail

---

**Version**: 1.0
**Last Updated**: 2025-12-19
