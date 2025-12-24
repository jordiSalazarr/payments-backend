package transfers

import (
	"database/sql"

	"payments.jordilaia.app/internal/contexts/transfers/domain/services"
	"payments.jordilaia.app/internal/contexts/transfers/features/createtransfer"
	"payments.jordilaia.app/internal/contexts/transfers/features/projections/transferreadmodel"
	"payments.jordilaia.app/internal/contexts/transfers/infrastructure/persistence"
	walletServices "payments.jordilaia.app/internal/contexts/wallets/domain/services"
	eventstore "payments.jordilaia.app/internal/shared/infrastructure/eventstore"
)

// TransfersContext holds all dependencies for the Transfers bounded context
type TransfersContext struct {
	// Command Handlers
	CreateTransferHandler *createtransfer.Handler

	// Projectors
	TransferReadModelProjector *transferreadmodel.Projector

	// Domain Services
	TransferService *services.TransferService

	// Repositories
	TransferRepository     *persistence.TransferRepository
	TransferReadRepository *persistence.TransferReadRepository
}

// WireTransfersContext sets up all dependencies for the Transfers context
func WireTransfersContext(
	eventStore eventstore.EventStore,
	db *sql.DB,
	walletService walletServices.WalletService,
) *TransfersContext {
	// Infrastructure layer - Repositories
	transferRepo := persistence.NewTransferRepository(eventStore)
	transferReadRepo := persistence.NewTransferReadRepository(db)

	// Domain layer - Domain Services
	transferService := services.NewTransferService(transferRepo, walletService)

	// Application layer - Command Handlers
	createTransferHandler := createtransfer.NewHandler(transferService)

	// Application layer - Projectors
	transferReadModelProjector := transferreadmodel.NewProjector(transferReadRepo)

	return &TransfersContext{
		CreateTransferHandler:      createTransferHandler,
		TransferReadModelProjector: transferReadModelProjector,
		TransferService:            transferService,
		TransferRepository:         transferRepo,
		TransferReadRepository:     transferReadRepo,
	}
}
