package main

import (
	"context"
	"database/sql"
	"errors"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/kurrent-io/KurrentDB-Client-Go/kurrentdb"

	"github.com/joho/godotenv"
	"payments.jordilaia.app/api"
	"payments.jordilaia.app/internal"
	"payments.jordilaia.app/internal/shared/infrastructure/eventstore/kurrent"

	// Refactored Users context
	"payments.jordilaia.app/internal/contexts/users/domain/friendship"
	"payments.jordilaia.app/internal/contexts/users/domain/user"
	"payments.jordilaia.app/internal/contexts/users/features/createfriendship"
	"payments.jordilaia.app/internal/contexts/users/features/createuser"
	"payments.jordilaia.app/internal/contexts/users/features/getuser"
	"payments.jordilaia.app/internal/contexts/users/features/listfriendships"
	userprojections "payments.jordilaia.app/internal/contexts/users/features/projections/friendshipreadmodel"
	userreadmodelprojection "payments.jordilaia.app/internal/contexts/users/features/projections/userreadmodel"
	userpersistence "payments.jordilaia.app/internal/contexts/users/infrastructure/persistence"

	// Refactored Wallets context
	walletservices "payments.jordilaia.app/internal/contexts/wallets/domain/services"
	"payments.jordilaia.app/internal/contexts/wallets/domain/wallet"
	"payments.jordilaia.app/internal/contexts/wallets/features/createwallet"
	"payments.jordilaia.app/internal/contexts/wallets/features/creditwallet"
	"payments.jordilaia.app/internal/contexts/wallets/features/eventhandlers"
	"payments.jordilaia.app/internal/contexts/wallets/features/getwallet"
	"payments.jordilaia.app/internal/contexts/wallets/features/listwallets"
	walletprojection "payments.jordilaia.app/internal/contexts/wallets/features/projections/walletreadmodel"
	walletpersistence "payments.jordilaia.app/internal/contexts/wallets/infrastructure/persistence"

	// Refactored Transfers context
	"payments.jordilaia.app/internal/contexts/transfers/domain/services"
	"payments.jordilaia.app/internal/contexts/transfers/domain/transfer"
	"payments.jordilaia.app/internal/contexts/transfers/features/createtransfer"
	transferprojection "payments.jordilaia.app/internal/contexts/transfers/features/projections/transferreadmodel"
	transferpersistence "payments.jordilaia.app/internal/contexts/transfers/infrastructure/persistence"
)

// Adapter structs to bridge between specific handlers and generic API interfaces
type commandAdapter struct {
	fn func(context.Context, interface{}) error
}

func (a commandAdapter) Handle(ctx context.Context, cmd interface{}) error {
	return a.fn(ctx, cmd)
}

type queryAdapter struct {
	fn func(context.Context, interface{}) (interface{}, error)
}

func (a queryAdapter) Handle(ctx context.Context, query interface{}) (interface{}, error) {
	return a.fn(ctx, query)
}

func main() {
	if err := godotenv.Load(".env.local"); err != nil {
		log.Println("⚠️  No se pudo cargar .env.local (quizás no existe)")
	}

	// Initialize database and projection runner
	r, db, err := internal.NewRunner()
	if err != nil && r == nil {
		log.Fatalf("could not create runner: %v", err)
		return
	}

	// Initialize event store
	eventsRepo, err := kurrent.NewKurrentService()
	if err != nil {
		log.Fatalf("could not create event store: %v", err)
		return
	}

	// ========================================
	// REPOSITORIES (Infrastructure Layer)
	// ========================================

	// User repositories
	userRepo := userpersistence.NewUserRepository(eventsRepo, db)
	userReadRepo := userpersistence.NewUserReadRepository(db)
	friendshipRepo := userpersistence.NewFriendshipRepository(eventsRepo, db)
	friendshipReadRepo := userpersistence.NewFriendshipReadRepository(db)

	// Wallet repositories
	walletRepo := walletpersistence.NewWalletRepository(eventsRepo, db)
	walletReadRepo := walletpersistence.NewWalletReadRepository(db)

	// Transfer repositories
	transferRepo := transferpersistence.NewTransferRepository(eventsRepo)
	transferReadRepo := transferpersistence.NewTransferReadRepository(db)

	// ========================================
	// DOMAIN SERVICES
	// ========================================

	// WalletService coordinates operations across multiple wallet aggregates
	walletService := walletservices.NewWalletService(eventsRepo)

	// TransferService coordinates transfer operations between Transfers and Wallets contexts
	transferService := services.NewTransferService(transferRepo, walletService)

	// ========================================
	// COMMAND HANDLERS (Use Cases)
	// ========================================

	// User commands
	createUserHandler := createuser.NewHandler(eventsRepo, userRepo)
	createFriendshipHandler := createfriendship.NewHandler(eventsRepo, friendshipRepo)

	// Wallet commands
	createWalletHandler := createwallet.NewHandler(walletRepo)
	creditWalletHandler := creditwallet.NewHandler(walletRepo)

	// Transfer commands
	createTransferHandler := createtransfer.NewHandler(transferService)

	// ========================================
	// QUERY HANDLERS (Use Cases)
	// ========================================

	// User queries
	getUserHandler := getuser.NewHandler(userReadRepo)
	listFriendshipsHandler := listfriendships.NewHandler(friendshipReadRepo)

	// Wallet queries
	getWalletHandler := getwallet.NewHandler(walletReadRepo)
	listWalletsHandler := listwallets.NewHandler(walletReadRepo)

	// ========================================
	// EVENT HANDLERS (Cross-Context)
	// ========================================

	// UserCreatedHandler - creates a wallet when a user is created
	userCreatedHandler := eventhandlers.NewUserCreatedHandler(createWalletHandler)

	// ========================================
	// PROJECTIONS (Read Model Updaters)
	// ========================================

	// User read model projections
	userReadModelProjector := userreadmodelprojection.NewProjector(db)
	r.Register(
		"user-read-model",
		internal.Options{
			EventTypes:     []string{user.UserCreatedEventName},
			DeduplicateIDs: true,
			ForceFromStart: true,
		},
		user.UserCreatedEventName, internal.Handler(func(ctx context.Context, tx *sql.Tx, re *kurrentdb.RecordedEvent) error {
			var event user.UserCreated
			if err := internal.Unmarshal(re.Data, &event); err != nil {
				return err
			}
			return userReadModelProjector.OnUserCreated(ctx, event)
		}),
	)

	// Friendship read model projections
	friendshipReadModelProjector := userprojections.NewProjector(db)
	r.Register(
		"friendship-read-model",
		internal.Options{
			EventTypes: []string{
				friendship.FriendshipCreatedEventName,
				friendship.FriendshipAcceptedEventName,
				friendship.FriendshipRevokedEventName,
			},
			DeduplicateIDs: true,
			ForceFromStart: true,
		},
		friendship.FriendshipCreatedEventName, internal.Handler(func(ctx context.Context, tx *sql.Tx, re *kurrentdb.RecordedEvent) error {
			var event friendship.FriendshipCreatedEvent
			if err := internal.Unmarshal(re.Data, &event); err != nil {
				return err
			}
			return friendshipReadModelProjector.OnFriendshipCreated(ctx, event)
		}),
		friendship.FriendshipAcceptedEventName, internal.Handler(func(ctx context.Context, tx *sql.Tx, re *kurrentdb.RecordedEvent) error {
			var event friendship.FriendshipAcceptedEvent
			if err := internal.Unmarshal(re.Data, &event); err != nil {
				return err
			}
			return friendshipReadModelProjector.OnFriendshipAccepted(ctx, event)
		}),
		friendship.FriendshipRevokedEventName, internal.Handler(func(ctx context.Context, tx *sql.Tx, re *kurrentdb.RecordedEvent) error {
			var event friendship.FriendshipRevokedEvent
			if err := internal.Unmarshal(re.Data, &event); err != nil {
				return err
			}
			return friendshipReadModelProjector.OnFriendshipRevoked(ctx, event)
		}),
	)

	// Wallet read model projections
	walletReadModelProjector := walletprojection.NewProjector(db)
	r.Register(
		"wallet-read-model",
		internal.Options{
			EventTypes: []string{
				wallet.WalletCreatedEventName,
				wallet.WalletCreditedEventName,
				wallet.WalletDebitedEventName,
			},
			DeduplicateIDs: true,
			ForceFromStart: true,
		},
		wallet.WalletCreatedEventName, internal.Handler(func(ctx context.Context, tx *sql.Tx, re *kurrentdb.RecordedEvent) error {
			var event wallet.WalletCreated
			if err := internal.Unmarshal(re.Data, &event); err != nil {
				return err
			}
			return walletReadModelProjector.OnWalletCreated(ctx, event)
		}),
		wallet.WalletCreditedEventName, internal.Handler(func(ctx context.Context, tx *sql.Tx, re *kurrentdb.RecordedEvent) error {
			var event wallet.WalletCredited
			if err := internal.Unmarshal(re.Data, &event); err != nil {
				return err
			}
			return walletReadModelProjector.OnWalletCredited(ctx, event)
		}),
		wallet.WalletDebitedEventName, internal.Handler(func(ctx context.Context, tx *sql.Tx, re *kurrentdb.RecordedEvent) error {
			var event wallet.WalletDebited
			if err := internal.Unmarshal(re.Data, &event); err != nil {
				return err
			}
			return walletReadModelProjector.OnWalletDebited(ctx, event)
		}),
	)

	// Transfer read model projections
	transferReadModelProjector := transferprojection.NewProjector(transferReadRepo)
	r.Register(
		"transfer-read-model",
		internal.Options{
			EventTypes: []string{
				transfer.TransferCreatedEventName,
				transfer.TransferCompletedEventName,
				transfer.TransferFailedEventName,
			},
			DeduplicateIDs: true,
			ForceFromStart: true,
		},
		transfer.TransferCreatedEventName, internal.Handler(func(ctx context.Context, tx *sql.Tx, re *kurrentdb.RecordedEvent) error {
			var event transfer.TransferCreated
			if err := internal.Unmarshal(re.Data, &event); err != nil {
				return err
			}
			return transferReadModelProjector.Handle(ctx, event)
		}),
		transfer.TransferCompletedEventName, internal.Handler(func(ctx context.Context, tx *sql.Tx, re *kurrentdb.RecordedEvent) error {
			var event transfer.TransferCompleted
			if err := internal.Unmarshal(re.Data, &event); err != nil {
				return err
			}
			return transferReadModelProjector.Handle(ctx, event)
		}),
		transfer.TransferFailedEventName, internal.Handler(func(ctx context.Context, tx *sql.Tx, re *kurrentdb.RecordedEvent) error {
			var event transfer.TransferFailed
			if err := internal.Unmarshal(re.Data, &event); err != nil {
				return err
			}
			return transferReadModelProjector.Handle(ctx, event)
		}),
	)

	// Cross-context event handlers (Domain Events)
	r.Register(
		"user-created-wallet-automation",
		internal.Options{
			EventTypes:     []string{user.UserCreatedEventName},
			DeduplicateIDs: true,
			ForceFromStart: true,
		},
		user.UserCreatedEventName, internal.Handler(func(ctx context.Context, tx *sql.Tx, re *kurrentdb.RecordedEvent) error {
			var event user.UserCreated
			if err := internal.Unmarshal(re.Data, &event); err != nil {
				return err
			}
			return userCreatedHandler.Handle(ctx, event)
		}),
	)

	// Start projection runner in background
	go func() {
		if err := r.Run(context.Background()); err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("projection runner stopped: %v", err)
		}
	}()

	// ========================================
	// API APPLICATION (HTTP Layer)
	// ========================================

	app := &api.App{
		CH: api.CommandHandlers{
			CreateUser: commandAdapter{fn: func(ctx context.Context, cmd interface{}) error {
				return createUserHandler.Handle(ctx, cmd.(createuser.Command))
			}},
			CreateAccount: commandAdapter{fn: func(ctx context.Context, cmd interface{}) error {
				return createWalletHandler.Handle(ctx, cmd.(createwallet.Command))
			}},
			CreateTransfer: commandAdapter{fn: func(ctx context.Context, cmd interface{}) error {
				return createTransferHandler.Handle(ctx, cmd.(createtransfer.Command))
			}},
			CreditWallet: commandAdapter{fn: func(ctx context.Context, cmd interface{}) error {
				return creditWalletHandler.Handle(ctx, cmd.(creditwallet.Command))
			}},
			CreateFriendship: commandAdapter{fn: func(ctx context.Context, cmd interface{}) error {
				return createFriendshipHandler.Handle(ctx, cmd.(createfriendship.Command))
			}},
		},
		QH: api.QueryHandlers{
			GetUser: queryAdapter{fn: func(ctx context.Context, query interface{}) (interface{}, error) {
				return getUserHandler.Handle(ctx, query.(getuser.Query))
			}},
			GetAccount: queryAdapter{fn: func(ctx context.Context, query interface{}) (interface{}, error) {
				return getWalletHandler.Handle(ctx, query.(getwallet.Query))
			}},
			GetWalletTransfers: queryAdapter{fn: func(ctx context.Context, query interface{}) (interface{}, error) {
				return listWalletsHandler.Handle(ctx, query.(listwallets.Query))
			}},
			GetUserWallets: queryAdapter{fn: func(ctx context.Context, query interface{}) (interface{}, error) {
				return listWalletsHandler.Handle(ctx, query.(listwallets.Query))
			}},
			ListUserFriendships: queryAdapter{fn: func(ctx context.Context, query interface{}) (interface{}, error) {
				return listFriendshipsHandler.Handle(ctx, query.(listfriendships.Query))
			}},
		},
	}

	log.Println("🚀 Starting server with refactored DDD architecture on :8088")
	app.Run("0.0.0.0:8088")
}
