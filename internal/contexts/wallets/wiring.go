package wallets

import (
	"database/sql"

	"payments.jordilaia.app/internal/contexts/wallets/features/createwallet"
	"payments.jordilaia.app/internal/contexts/wallets/features/creditwallet"
	"payments.jordilaia.app/internal/contexts/wallets/features/debitwallet"
	"payments.jordilaia.app/internal/contexts/wallets/features/getwallet"
	"payments.jordilaia.app/internal/contexts/wallets/features/listwallets"
	"payments.jordilaia.app/internal/contexts/wallets/features/projections/walletreadmodel"
	"payments.jordilaia.app/internal/contexts/wallets/infrastructure/persistence"
	shared "payments.jordilaia.app/internal/shared/infrastructure/eventstore"
)

// Handlers contains all the command and query handlers for the Wallets context
type Handlers struct {
	// Command handlers
	CreateWallet *createwallet.Handler
	CreditWallet *creditwallet.Handler
	DebitWallet  *debitwallet.Handler

	// Query handlers
	GetWallet   *getwallet.Handler
	ListWallets *listwallets.Handler

	// Projectors
	WalletProjector *walletreadmodel.Projector
}

// WireHandlers creates and wires up all handlers for the Wallets context.
// This implements the dependency injection pattern for clean architecture.
func WireHandlers(eventStore shared.EventStore, db *sql.DB) *Handlers {
	// Wire up repositories
	walletRepo := persistence.NewWalletRepository(eventStore, db)

	// Wire up read repository
	walletReadRepo := persistence.NewWalletReadRepository(db)

	// Wire up command handlers
	createWalletHandler := createwallet.NewHandler(walletRepo)
	creditWalletHandler := creditwallet.NewHandler(walletRepo)
	debitWalletHandler := debitwallet.NewHandler(walletRepo)

	// Wire up query handlers
	getWalletHandler := getwallet.NewHandler(walletReadRepo)
	listWalletsHandler := listwallets.NewHandler(walletReadRepo)

	// Wire up projectors
	walletProjector := walletreadmodel.NewProjector(db)

	return &Handlers{
		CreateWallet:    createWalletHandler,
		CreditWallet:    creditWalletHandler,
		DebitWallet:     debitWalletHandler,
		GetWallet:       getWalletHandler,
		ListWallets:     listWalletsHandler,
		WalletProjector: walletProjector,
	}
}
