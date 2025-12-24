package users

import (
	"database/sql"

	"payments.jordilaia.app/internal/contexts/users/features/acceptfriendship"
	"payments.jordilaia.app/internal/contexts/users/features/createfriendship"
	"payments.jordilaia.app/internal/contexts/users/features/createuser"
	"payments.jordilaia.app/internal/contexts/users/features/getuser"
	"payments.jordilaia.app/internal/contexts/users/features/listfriendships"
	"payments.jordilaia.app/internal/contexts/users/features/projections/friendshipreadmodel"
	"payments.jordilaia.app/internal/contexts/users/features/projections/userreadmodel"
	"payments.jordilaia.app/internal/contexts/users/features/revokefriendship"
	"payments.jordilaia.app/internal/contexts/users/infrastructure/persistence"
	shared "payments.jordilaia.app/internal/shared/infrastructure/eventstore"
)

// Handlers contains all the command and query handlers for the Users context
type Handlers struct {
	// Command handlers
	CreateUser       *createuser.Handler
	CreateFriendship *createfriendship.Handler
	AcceptFriendship *acceptfriendship.Handler
	RevokeFriendship *revokefriendship.Handler

	// Query handlers
	GetUser         *getuser.Handler
	ListFriendships *listfriendships.Handler

	// Projectors
	UserProjector       *userreadmodel.Projector
	FriendshipProjector *friendshipreadmodel.Projector
}

// WireHandlers creates and wires up all handlers for the Users context.
// This implements the dependency injection pattern for clean architecture.
func WireHandlers(eventStore shared.EventStore, db *sql.DB) *Handlers {
	// Wire up repositories
	userRepo := persistence.NewUserRepository(eventStore, db)
	friendshipRepo := persistence.NewFriendshipRepository(eventStore, db)

	// Wire up read repositories
	userReadRepo := persistence.NewUserReadRepository(db)
	friendshipReadRepo := persistence.NewFriendshipReadRepository(db)

	// Wire up command handlers
	createUserHandler := createuser.NewHandler(eventStore, userRepo)
	createFriendshipHandler := createfriendship.NewHandler(eventStore, friendshipRepo)
	acceptFriendshipHandler := acceptfriendship.NewHandler(eventStore, friendshipRepo)
	revokeFriendshipHandler := revokefriendship.NewHandler(eventStore, friendshipRepo)

	// Wire up query handlers
	getUserHandler := getuser.NewHandler(userReadRepo)
	listFriendshipsHandler := listfriendships.NewHandler(friendshipReadRepo)

	// Wire up projectors
	userProjector := userreadmodel.NewProjector(db)
	friendshipProjector := friendshipreadmodel.NewProjector(db)

	return &Handlers{
		CreateUser:          createUserHandler,
		CreateFriendship:    createFriendshipHandler,
		AcceptFriendship:    acceptFriendshipHandler,
		RevokeFriendship:    revokeFriendshipHandler,
		GetUser:             getUserHandler,
		ListFriendships:     listFriendshipsHandler,
		UserProjector:       userProjector,
		FriendshipProjector: friendshipProjector,
	}
}
