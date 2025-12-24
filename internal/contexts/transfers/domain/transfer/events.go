package transfer

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"payments.jordilaia.app/internal/shared/domain"
	"payments.jordilaia.app/internal/shared/domain/valueobjects"
)

const (
	TransferCreatedEventName    = "transfer.created"
	TransferCreatedEventVersion = 1

	TransferCompletedEventName    = "transfer.completed"
	TransferCompletedEventVersion = 1

	TransferFailedEventName    = "transfer.failed"
	TransferFailedEventVersion = 1
)

// TransferCreated is emitted when a new transfer is created
type TransferCreated struct {
	domain.BaseEvent
	TransferID   string
	Name         string
	Description  string
	Category     string
	Amount       valueobjects.Money
	FromWalletID string
	ToWalletID   string
	Direction    string
	CreatedAt    time.Time
}

// NewTransferCreated creates a new TransferCreated event
func NewTransferCreated(
	transferID, name, description string,
	category Category,
	amount valueobjects.Money,
	fromWalletID, toWalletID string,
	direction Direction,
	createdAt time.Time,
) TransferCreated {
	return TransferCreated{
		BaseEvent: domain.NewBaseEvent(
			TransferCreatedEventName,
			"transfer",
			transferID,
			TransferCreatedEventVersion,
		),
		TransferID:   transferID,
		Name:         name,
		Description:  description,
		Category:     category.String(),
		Amount:       amount,
		FromWalletID: fromWalletID,
		ToWalletID:   toWalletID,
		Direction:    direction.String(),
		CreatedAt:    createdAt,
	}
}

// EventData returns the event data as JSON
func (e TransferCreated) EventData() []byte {
	data, _ := json.Marshal(e)
	return data
}

// TransferCompleted is emitted when a transfer is completed
type TransferCompleted struct {
	domain.BaseEvent
	TransferID  string
	CompletedAt time.Time
}

// NewTransferCompleted creates a new TransferCompleted event
func NewTransferCompleted(transferID string, completedAt time.Time) TransferCompleted {
	return TransferCompleted{
		BaseEvent: domain.NewBaseEvent(
			TransferCompletedEventName,
			"transfer",
			transferID,
			TransferCompletedEventVersion,
		),
		TransferID:  transferID,
		CompletedAt: completedAt,
	}
}

// EventData returns the event data as JSON
func (e TransferCompleted) EventData() []byte {
	data, _ := json.Marshal(e)
	return data
}

// TransferFailed is emitted when a transfer fails
type TransferFailed struct {
	domain.BaseEvent
	TransferID string
	Reason     string
	FailedAt   time.Time
}

// NewTransferFailed creates a new TransferFailed event
func NewTransferFailed(transferID, reason string, failedAt time.Time) TransferFailed {
	return TransferFailed{
		BaseEvent: domain.NewBaseEvent(
			TransferFailedEventName,
			"transfer",
			transferID,
			TransferFailedEventVersion,
		),
		TransferID: transferID,
		Reason:     reason,
		FailedAt:   failedAt,
	}
}

// EventData returns the event data as JSON
func (e TransferFailed) EventData() []byte {
	data, _ := json.Marshal(e)
	return data
}

// Register events for deserialization
func init() {
	// This would be used by an event registry if we had one
	_ = uuid.New()
}
