package eventhandlers

import (
	"context"
	"encoding/json"
	"fmt"

	"payments.jordilaia.app/internal/contexts/wallets/features/createwallet"
	"payments.jordilaia.app/internal/shared/domain"
)

// UserCreatedHandler handles the user.created event to automatically create a wallet for new users.
// This demonstrates cross-context communication through domain events.
type UserCreatedHandler struct {
	createWalletHandler *createwallet.Handler
}

// NewUserCreatedHandler creates a new handler for user.created events.
func NewUserCreatedHandler(createWalletHandler *createwallet.Handler) *UserCreatedHandler {
	return &UserCreatedHandler{
		createWalletHandler: createWalletHandler,
	}
}

// Handle processes the user.created event and creates a default wallet.
func (h *UserCreatedHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	// Parse the event to extract user ID
	// Note: We're using the aggregate ID from the event as the user ID
	userId := event.AggregateID()

	// We need to get the user's name from the event data for the wallet title
	// Parse event data as JSON
	eventData := make(map[string]interface{})
	if err := json.Unmarshal([]byte(fmt.Sprintf("%v", event)), &eventData); err != nil {
		// Fallback if we can't parse - use default title
		return h.createDefaultWallet(ctx, userId, "Default Wallet")
	}

	// Extract name if available
	name, ok := eventData["Name"].(string)
	if !ok || name == "" {
		name = "Default Wallet"
	} else {
		name = fmt.Sprintf("%s's Wallet", name)
	}

	return h.createDefaultWallet(ctx, userId, name)
}

func (h *UserCreatedHandler) createDefaultWallet(ctx context.Context, userId, title string) error {
	// Create a default wallet with 0 balance in EUR
	cmd := createwallet.Command{
		UserId:         userId,
		Title:          title,
		Currency:       "EUR",
		InitialBalance: 0,
	}

	return h.createWalletHandler.Handle(ctx, cmd)
}

// SubscribedEvents returns the list of event types this handler subscribes to.
func (h *UserCreatedHandler) SubscribedEvents() []string {
	return []string{"user.created"}
}
