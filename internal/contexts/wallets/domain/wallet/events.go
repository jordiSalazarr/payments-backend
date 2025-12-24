package wallet

import (
	"time"

	"payments.jordilaia.app/internal/shared/domain"
	"payments.jordilaia.app/internal/shared/domain/valueobjects"
)

// Event type constants
const (
	EventTypeWalletCreated  = "wallet.created"
	EventTypeWalletCredited = "wallet.credited"
	EventTypeWalletDebited  = "wallet.debited"
)

// Event name constants (aliases for external use)
const (
	WalletCreatedEventName  = EventTypeWalletCreated
	WalletCreditedEventName = EventTypeWalletCredited
	WalletDebitedEventName  = EventTypeWalletDebited
)

// Event version constants
const (
	EventVersionWalletCreated  = 1
	EventVersionWalletCredited = 1
	EventVersionWalletDebited  = 1
)

// WalletCreated is raised when a new wallet is created.
type WalletCreated struct {
	domain.BaseEvent
	WalletId       string
	UserId         string
	Title          string
	InitialBalance valueobjects.Money
	CreatedAt      time.Time
}

// WalletCredited is raised when money is added to a wallet.
type WalletCredited struct {
	domain.BaseEvent
	WalletId   string
	Amount     valueobjects.Money
	TransferId string
	CreditedAt time.Time
}

// WalletDebited is raised when money is removed from a wallet.
type WalletDebited struct {
	domain.BaseEvent
	WalletId   string
	Amount     valueobjects.Money
	TransferId string
	DebitedAt  time.Time
}
