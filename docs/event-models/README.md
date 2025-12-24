# Wallet Features - Event Modeling Diagrams

This directory contains comprehensive event modeling diagrams for all wallet features in the DDD payments system.

## Overview

Event modeling is a visual technique for designing event-sourced systems. Each diagram shows the complete flow from user interaction through commands, domain logic, events, and read models.

## Diagram Components

Each event model diagram uses color-coded boxes to represent different architectural elements:

- **Blue (Screen)**: User interface or trigger points
- **Yellow (Command)**: Write operations that change system state
- **Green (Aggregate)**: Domain logic and business rules
- **Red (Event)**: Domain events that capture state changes
- **Purple (Automation)**: Event handlers and projectors
- **Light Blue (Read Model)**: Denormalized data optimized for queries
- **Cyan (Query/DTO)**: Read operations and data transfer objects

## Available Diagrams

### 1. Create Wallet (`wallet-create.excalidraw`)
**Type**: Command Flow
**Handler**: `createwallet.Handler`
**Endpoint**: `POST /v1/accounts`

Flow: Screen → Command → Aggregate → Event → Automation → Read Model

Creates a new wallet for a user with validation of title, initial balance, and currency.

**Key Business Rules**:
- Title: 1-50 characters
- Initial Balance: 0-10,000,000
- Valid ISO currency code required

---

### 2. Credit Wallet (`wallet-credit.excalidraw`)
**Type**: Command Flow
**Handler**: `creditwallet.Handler`
**Endpoint**: `POST /v1/wallets/credit`

Flow: Trigger → Command → Aggregate → Event → Automation → Read Model

Adds money to a wallet (e.g., when receiving a transfer).

**Key Business Rules**:
- Amount must be > 0
- Currency must match wallet currency
- TransferId for idempotency
- Event sourcing: Wallet loaded from event stream

---

### 3. Debit Wallet (`wallet-debit.excalidraw`)
**Type**: Command Flow
**Handler**: `debitwallet.Handler`
**Endpoint**: Not directly exposed (used by Transfer context)

Flow: Trigger → Command → Aggregate → Event → Automation → Read Model

Removes money from a wallet (e.g., when sending a transfer).

**Key Business Rules**:
- Amount must be > 0
- Currency must match wallet currency
- Sufficient balance required
- TransferId for idempotency
- Event sourcing: Wallet loaded from event stream

---

### 4. Get Wallet (`wallet-get.excalidraw`)
**Type**: Query Flow (CQRS)
**Handler**: `getwallet.Handler`
**Endpoint**: `GET /v1/wallets/:id`

Flow: Screen → Query → Handler → Read Model → DTO → Screen

Retrieves a single wallet by ID.

**CQRS Characteristics**:
- Pure read operation
- Never touches Event Store
- Queries denormalized read model directly
- Fast, optimized for single lookups
- Eventually consistent with event stream

---

### 5. List Wallets (`wallet-list.excalidraw`)
**Type**: Query Flow (CQRS)
**Handler**: `listwallets.Handler`
**Endpoint**: `GET /v1/wallets?user_id=X&limit=20&offset=0`

Flow: Screen → Query → Handler → Read Model → DTO → Screen

Lists all wallets for a user with pagination.

**Pagination**:
- Default limit: 20
- Max limit: 100
- Offset for pagination
- Total count returned

**CQRS Characteristics**:
- Pure read operation
- Never touches Event Store
- Optimized for list views
- Eventually consistent

---

### 6. Auto-Create Wallet (`wallet-auto-create.excalidraw`)
**Type**: Cross-Context Automation
**Handler**: `UserCreatedHandler`
**Pattern**: Event-Driven Integration

Flow: Users Context → user.created Event → Event Bus → Event Handler → Create Wallet Command → Wallet Created

Automatically creates a default wallet when a new user registers.

**Cross-Context Integration**:
- Users Context publishes `user.created` event
- Wallets Context subscribes via `UserCreatedHandler`
- Automatically invokes CreateWallet feature
- No direct coupling between contexts

**Default Wallet Settings**:
- Title: "{UserName}'s Wallet" or "Default Wallet"
- Currency: EUR
- Initial Balance: 0

**Benefits**:
- Decoupled bounded contexts
- Automatic user onboarding
- Event-driven architecture
- Eventual consistency

---

## Architecture Patterns

### Event Sourcing
Commands (Create, Credit, Debit) use event sourcing:
- Wallet state rebuilt from event stream
- All state changes recorded as events
- Event store is source of truth
- Complete audit trail

### CQRS (Command Query Responsibility Segregation)
- **Write Side**: Commands → Aggregate → Events → Event Store
- **Read Side**: Queries → Read Model (PostgreSQL)
- Separate models optimized for their use case
- Eventually consistent read models

### Projection
`WalletReadModelProjector` maintains the `wallets_read` table:
- Subscribes to: `wallet.created`, `wallet.credited`, `wallet.debited`
- Updates denormalized view for fast queries
- Eventually consistent with event store

### Domain Events
All events follow consistent naming:
- Event type: `{aggregate}.{action}` (e.g., `wallet.created`)
- Version: v1 (for event schema evolution)
- Immutable once published
- Published to KurrentDB event store

---

## File Locations

All diagrams are located in:
```
/docs/event-models/
├── README.md (this file)
├── wallet-create.excalidraw
├── wallet-credit.excalidraw
├── wallet-debit.excalidraw
├── wallet-get.excalidraw
├── wallet-list.excalidraw
└── wallet-auto-create.excalidraw
```

Source code for features:
```
/internal/contexts/wallets/
├── domain/wallet/
│   ├── wallet.go (Aggregate)
│   └── events.go (Domain Events)
├── features/
│   ├── createwallet/
│   ├── creditwallet/
│   ├── debitwallet/
│   ├── getwallet/
│   ├── listwallets/
│   ├── projections/walletreadmodel/
│   └── eventhandlers/user_created_handler.go
└── infrastructure/persistence/
    ├── wallet_repository.go (Event Store)
    └── wallet_read_repository.go (Read Model)
```

---

## Opening the Diagrams

These diagrams are in Excalidraw format. You can open them using:

1. **Excalidraw Web**: https://excalidraw.com
   - Drag and drop the `.excalidraw` file

2. **VS Code Extension**: Excalidraw VS Code extension
   - Install from marketplace
   - Open `.excalidraw` files directly

3. **Excalidraw Desktop**: Download from https://github.com/excalidraw/excalidraw-desktop

---

## Event Modeling Resources

To learn more about event modeling:
- https://eventmodeling.org/
- https://www.eventstore.com/event-sourcing
- https://martinfowler.com/bliki/CQRS.html
- https://www.eventstore.com/blog/what-is-event-sourcing

---

## Summary

These diagrams provide a complete visual specification of the Wallets bounded context:

- **3 Command Flows**: Create, Credit, Debit (write operations)
- **2 Query Flows**: Get, List (read operations)
- **1 Automation Flow**: Auto-create on user registration (cross-context)

All following DDD, CQRS, Event Sourcing, and Vertical Slice Architecture patterns.
