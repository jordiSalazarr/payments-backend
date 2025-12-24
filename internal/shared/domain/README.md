# Shared Kernel - Domain Primitives

This directory contains the **Shared Kernel** for the PaymentsLaia application. The Shared Kernel includes reusable domain primitives, base types, and patterns that are used across all bounded contexts.

## 📦 What's in the Shared Kernel?

### Base Types

#### `AggregateRoot` (aggregate.go)
Base type for all aggregates in the system. Provides event sourcing functionality:
- Event recording and retrieval
- Version tracking
- Event application for state reconstruction

**Usage:**
```go
type User struct {
    domain.AggregateRoot  // Embed the base type

    name  string
    email Email
}

func (u *User) Apply(event domain.DomainEvent) error {
    switch e := event.(type) {
    case UserCreated:
        u.name = e.Name
        // ...
    }
    return nil
}
```

#### `Entity` (entity.go)
Interface and base type for domain entities that have identity but aren't aggregate roots.

#### `DomainEvent` Interface (event.go)
Standard interface for all domain events with:
- Event ID, name, and version
- Aggregate type and ID
- Timestamp

#### `BaseEvent` (event.go)
Base implementation of DomainEvent that concrete events can embed.

**Usage:**
```go
type UserCreated struct {
    domain.BaseEvent

    Name  string
    Email string
}

func NewUserCreated(userID, name, email string) UserCreated {
    return UserCreated{
        BaseEvent: domain.NewBaseEvent(
            "user.created",  // event name
            "user",          // aggregate type
            userID,          // aggregate ID
            1,               // event version
        ),
        Name:  name,
        Email: email,
    }
}
```

### Stream Naming (stream.go)

Provides consistent event stream naming across the application:

```go
streamID := domain.UserStream(userID)
// Returns: "user:{userID}"

streamID := domain.WalletStream(walletID)
// Returns: "wallet:{walletID}"
```

### Value Objects (valueobjects/)

#### `Money`
Represents monetary amounts with currency validation.
- Immutable
- Currency-aware operations (add, subtract, multiply)
- Validation (no negative amounts, valid currency codes)

**Usage:**
```go
money, err := valueobjects.NewMoney(1000, "USD")  // $10.00
if err != nil {
    return err
}

total, err := money.Add(other)
if err != nil {
    return err
}
```

#### `Email`
Represents email addresses with validation.
- Automatic normalization to lowercase
- RFC 5322 format validation
- Immutable

**Usage:**
```go
email, err := valueobjects.NewEmail("user@example.com")
if err != nil {
    return err
}

domain := email.Domain()  // "example.com"
```

### Errors (errors.go)

Common domain errors:
- `ErrUnknownEvent` - Unknown event type in Apply()
- `ErrInvalidAggregateID` - Invalid aggregate ID
- `ErrAggregateNotFound` - Aggregate not found
- `ErrConcurrencyConflict` - Version mismatch

## 🎯 Design Principles

### What Belongs in Shared Kernel?

✅ **Include:**
- Base types used by all aggregates (AggregateRoot, Entity)
- Universal value objects (Money, Email)
- Event infrastructure (DomainEvent interface)
- Stream naming conventions
- Common domain errors (not context-specific)

❌ **Exclude:**
- Business logic (belongs in bounded contexts)
- Application services
- Infrastructure concerns (event store, database)
- Context-specific value objects (e.g., FriendshipStatus, TransferCategory)

### Golden Rule
**If removing it would break multiple bounded contexts, it belongs here. If only one context uses it, it belongs in that context.**

## 📚 Migration Guide

### Before (Old Pattern)
```go
type User struct {
    ID        string
    Name      string
    Mail      string
    Changes   []types.Event
    CreatedAt time.Time
}

func (u *User) record(e types.Event) {
    u.Apply(e)
    u.Changes = append(u.Changes, e)
}

func (u *User) PullChanges() []types.Event {
    out := u.Changes
    u.Changes = nil
    return out
}

func (u *User) Apply(event types.Event) {
    // ...
}
```

### After (New Pattern with Shared Kernel)
```go
type User struct {
    domain.AggregateRoot  // Inherit event sourcing functionality

    // Private fields with getters
    name      string
    email     valueobjects.Email
    createdAt time.Time
}

// Public getters
func (u *User) Name() string { return u.name }
func (u *User) Email() valueobjects.Email { return u.email }

// Domain behavior
func (u *User) ChangePassword(newPassword string) error {
    u.password = newPassword

    event := NewUserPasswordChanged(u.GetID(), time.Now())
    u.RecordChange(event)  // Inherited from AggregateRoot

    return nil
}

// Apply for event sourcing
func (u *User) Apply(event domain.DomainEvent) error {
    switch e := event.(type) {
    case UserCreated:
        u.name = e.Name
        u.email, _ = valueobjects.NewEmail(e.Email)
    default:
        return domain.ErrUnknownEvent
    }
    return nil
}

// LoadFromHistory uses the base implementation
func (u *User) LoadFromHistory(events []domain.DomainEvent) error {
    return u.AggregateRoot.LoadFromHistory(events, u.Apply)
}
```

## 🔍 Key Improvements

1. **No Duplication**: Event sourcing logic (record, PullChanges, version) is in one place
2. **Encapsulation**: Private fields with public getters
3. **Type Safety**: Value objects (Email, Money) with validation
4. **Consistency**: All aggregates follow the same pattern
5. **Versioning**: Built-in support for event versioning
6. **Clear Separation**: Domain logic in aggregates, infrastructure elsewhere

## 📖 Example: Complete Aggregate

See `internal/contexts/users/domain/user/` for a complete example of:
- Aggregate root using the Shared Kernel
- Domain events embedding BaseEvent
- Private fields with getters
- Domain behavior methods
- Repository interface

## 🚀 Next Steps

1. Refactor existing aggregates to use Shared Kernel
2. Migrate from public fields to private fields with getters
3. Replace `sharedTypes.Money` with `valueobjects.Money`
4. Use `StreamIdentifier` for consistent stream naming
5. Add event versioning to all events

## 📝 Testing

All Shared Kernel types should have comprehensive unit tests:

```bash
go test ./internal/shared/domain/...
go test ./internal/shared/domain/valueobjects/...
```

## 🤝 Contributing

When adding to the Shared Kernel:
1. Ensure it's truly universal (used by multiple contexts)
2. Keep it simple and focused
3. Add comprehensive documentation
4. Include unit tests
5. Consider backward compatibility
