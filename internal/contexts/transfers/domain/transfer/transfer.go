package transfer

import (
	"time"

	"github.com/google/uuid"
	"payments.jordilaia.app/internal/shared/domain"
	"payments.jordilaia.app/internal/shared/domain/valueobjects"
)

// Transfer is an aggregate root representing a money transfer between wallets
type Transfer struct {
	domain.AggregateRoot

	// Private fields with getters (proper encapsulation)
	id           string
	name         string
	description  string
	category     Category
	amount       valueobjects.Money
	fromWalletID string
	toWalletID   string
	status       Status
	direction    Direction
	createdAt    time.Time
	updatedAt    time.Time
	completedAt  *time.Time
}

// NewTransfer creates a new Transfer aggregate
func NewTransfer(
	name, description string,
	category Category,
	amount valueobjects.Money,
	fromWalletID, toWalletID string,
	direction Direction,
) (*Transfer, error) {
	// Validate inputs
	if name == "" {
		return nil, ErrInvalidName
	}
	if description == "" {
		return nil, ErrInvalidDescription
	}
	if !category.IsValid() {
		return nil, ErrInvalidCategory
	}
	if amount.Amount() <= 0 || amount.Amount() >= 10000000 {
		return nil, ErrInvalidAmount
	}
	if fromWalletID == "" {
		return nil, ErrInvalidFromWallet
	}
	if toWalletID == "" {
		return nil, ErrInvalidToWallet
	}
	if fromWalletID == toWalletID {
		return nil, ErrSameWallet
	}

	// Create aggregate
	t := &Transfer{
		id:           uuid.NewString(),
		name:         name,
		description:  description,
		category:     category,
		amount:       amount,
		fromWalletID: fromWalletID,
		toWalletID:   toWalletID,
		status:       StatusCreated,
		direction:    direction,
		createdAt:    time.Now(),
		updatedAt:    time.Now(),
	}

	// Record creation event
	event := NewTransferCreated(
		t.id,
		t.name,
		t.description,
		t.category,
		t.amount,
		t.fromWalletID,
		t.toWalletID,
		t.direction,
		t.createdAt,
	)
	t.RecordChange(event)

	return t, nil
}

// Getters (proper encapsulation)
func (t *Transfer) ID() string                 { return t.id }
func (t *Transfer) Name() string               { return t.name }
func (t *Transfer) Description() string        { return t.description }
func (t *Transfer) Category() Category         { return t.category }
func (t *Transfer) Amount() valueobjects.Money { return t.amount }
func (t *Transfer) FromWalletID() string       { return t.fromWalletID }
func (t *Transfer) ToWalletID() string         { return t.toWalletID }
func (t *Transfer) Status() Status             { return t.status }
func (t *Transfer) Direction() Direction       { return t.direction }
func (t *Transfer) CreatedAt() time.Time       { return t.createdAt }
func (t *Transfer) UpdatedAt() time.Time       { return t.updatedAt }
func (t *Transfer) CompletedAt() *time.Time    { return t.completedAt }

// Complete marks the transfer as completed (domain behavior)
func (t *Transfer) Complete() error {
	if t.status.IsCompleted() {
		return ErrTransferAlreadyCompleted
	}
	if t.status.IsFailed() {
		return ErrCannotCompleteFailedTransfer
	}
	if !t.status.CanComplete() {
		return ErrInvalidStatusTransition
	}

	now := time.Now()
	t.status = StatusCompleted
	t.completedAt = &now
	t.updatedAt = now

	event := NewTransferCompleted(t.id, now)
	t.RecordChange(event)

	return nil
}

// Fail marks the transfer as failed
func (t *Transfer) Fail(reason string) error {
	if t.status.IsCompleted() {
		return ErrTransferAlreadyCompleted
	}

	t.status = StatusFailed
	t.updatedAt = time.Now()

	event := NewTransferFailed(t.id, reason, t.updatedAt)
	t.RecordChange(event)

	return nil
}

// Apply reconstructs the aggregate state from an event (event sourcing)
func (t *Transfer) Apply(event domain.DomainEvent) error {
	switch e := event.(type) {
	case TransferCreated:
		t.id = e.TransferID
		t.name = e.Name
		t.description = e.Description
		t.category, _ = NewCategory(e.Category)
		t.amount = e.Amount
		t.fromWalletID = e.FromWalletID
		t.toWalletID = e.ToWalletID
		t.direction = NewDirection(e.Direction)
		t.status = StatusCreated
		t.createdAt = e.CreatedAt
		t.updatedAt = e.CreatedAt

	case TransferCompleted:
		t.status = StatusCompleted
		t.completedAt = &e.CompletedAt
		t.updatedAt = e.CompletedAt

	case TransferFailed:
		t.status = StatusFailed
		t.updatedAt = e.FailedAt

	default:
		return domain.ErrUnknownEvent
	}

	return nil
}

// LoadFromHistory reconstructs the Transfer state from event history
func (t *Transfer) LoadFromHistory(events []domain.DomainEvent) error {
	for _, event := range events {
		if err := t.Apply(event); err != nil {
			return err
		}
	}
	return nil
}
