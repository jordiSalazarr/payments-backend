package wallet

import (
	"time"

	"github.com/google/uuid"
	"payments.jordilaia.app/internal/shared/domain"
	"payments.jordilaia.app/internal/shared/domain/valueobjects"
)

// Wallet is an aggregate root representing a user's financial account.
// It manages balance through credits and debits while enforcing business rules.
type Wallet struct {
	domain.AggregateRoot

	id        string
	balance   valueobjects.Money
	title     string
	userId    string
	createdAt time.Time
	updatedAt time.Time
}

// NewWallet creates a new Wallet aggregate.
// This is a factory method for creating new wallets with validation.
func NewWallet(userId string, title string, initialBalance valueobjects.Money) (*Wallet, error) {
	// Validate inputs
	if userId == "" {
		return nil, ErrInvalidUserId
	}
	if title == "" || len(title) > 50 {
		return nil, ErrInvalidTitle
	}
	if initialBalance.Amount() < 0 || initialBalance.Amount() > 10000000 {
		return nil, ErrInvalidAmount
	}

	// Generate wallet ID
	walletId := uuid.NewString()
	now := time.Now()

	w := &Wallet{}
	w.SetID(walletId)

	// Record the creation event
	event := &WalletCreated{
		BaseEvent: domain.NewBaseEvent(
			EventTypeWalletCreated,
			"wallet",
			walletId,
			EventVersionWalletCreated,
		),
		WalletId:       walletId,
		UserId:         userId,
		Title:          title,
		InitialBalance: initialBalance,
		CreatedAt:      now,
	}

	w.RecordChange(event)
	w.Apply(event)

	return w, nil
}

// LoadFromHistory rebuilds the wallet aggregate from its event history.
func (w *Wallet) LoadFromHistory(events []domain.DomainEvent) error {
	for _, event := range events {
		w.Apply(event)
	}
	w.ClearChanges()
	return nil
}

// Apply applies a domain event to rebuild the aggregate state.
// This is used for both event sourcing reconstruction and new event application.
func (w *Wallet) Apply(event domain.DomainEvent) {
	switch e := event.(type) {
	case *WalletCreated:
		w.id = e.WalletId
		w.userId = e.UserId
		w.title = e.Title
		w.balance = e.InitialBalance
		w.createdAt = e.CreatedAt
		w.updatedAt = e.CreatedAt
		w.SetID(e.WalletId)

	case *WalletCredited:
		newBalance, _ := w.balance.Add(e.Amount)
		w.balance = newBalance
		w.updatedAt = e.CreditedAt

	case *WalletDebited:
		newBalance, _ := w.balance.Subtract(e.Amount)
		w.balance = newBalance
		w.updatedAt = e.DebitedAt
	}
}

// Credit adds money to the wallet.
// Business rule: Amount must be positive and currency must match wallet currency.
func (w *Wallet) Credit(amount valueobjects.Money, transferId string) error {
	// Validate amount
	if amount.Amount() <= 0 {
		return ErrInvalidAmount
	}

	// Check currency match
	if amount.Currency() != w.balance.Currency() {
		return ErrCurrencyMismatch
	}

	// Record the credit event
	now := time.Now()
	event := &WalletCredited{
		BaseEvent: domain.NewBaseEvent(
			EventTypeWalletCredited,
			"wallet",
			w.id,
			EventVersionWalletCredited,
		),
		WalletId:   w.id,
		Amount:     amount,
		TransferId: transferId,
		CreditedAt: now,
	}

	w.RecordChange(event)
	w.Apply(event)

	return nil
}

// Debit removes money from the wallet.
// Business rules: Amount must be positive, sufficient balance, currency must match.
func (w *Wallet) Debit(amount valueobjects.Money, transferId string) error {
	// Validate amount
	if amount.Amount() <= 0 {
		return ErrInvalidAmount
	}

	// Check currency match
	if amount.Currency() != w.balance.Currency() {
		return ErrCurrencyMismatch
	}

	// Check sufficient balance
	if w.balance.Amount() < amount.Amount() {
		return ErrInsufficientBalance
	}

	// Record the debit event
	now := time.Now()
	event := &WalletDebited{
		BaseEvent: domain.NewBaseEvent(
			EventTypeWalletDebited,
			"wallet",
			w.id,
			EventVersionWalletDebited,
		),
		WalletId:   w.id,
		Amount:     amount,
		TransferId: transferId,
		DebitedAt:  now,
	}

	w.RecordChange(event)
	w.Apply(event)

	return nil
}

// Getters - Following encapsulation principle

func (w *Wallet) ID() string {
	return w.id
}

func (w *Wallet) Balance() valueobjects.Money {
	return w.balance
}

func (w *Wallet) Title() string {
	return w.title
}

func (w *Wallet) UserId() string {
	return w.userId
}

func (w *Wallet) CreatedAt() time.Time {
	return w.createdAt
}

func (w *Wallet) UpdatedAt() time.Time {
	return w.updatedAt
}
