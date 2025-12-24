package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// Generic handler interfaces for CQRS
type CommandHandler[C any] interface {
	Handle(ctx context.Context, cmd C) error
}

type QueryHandler[Q any, R any] interface {
	Handle(ctx context.Context, query Q) (R, error)
}

// Command handlers with their command types
type CreateUserCommand interface{}
type CreateWalletCommand interface{}
type CreateTransferCommand interface{}
type CreditWalletCommand interface{}
type CreateFriendshipCommand interface{}

type CommandHandlers struct {
	CreateUser       interface{ Handle(context.Context, interface{}) error }
	CreateAccount    interface{ Handle(context.Context, interface{}) error }
	CreateTransfer   interface{ Handle(context.Context, interface{}) error }
	CreditWallet     interface{ Handle(context.Context, interface{}) error }
	CreateFriendship interface{ Handle(context.Context, interface{}) error }
}

type QueryHandlers struct {
	GetUser             interface{ Handle(context.Context, interface{}) (interface{}, error) }
	GetAccount          interface{ Handle(context.Context, interface{}) (interface{}, error) }
	GetUserWallets      interface{ Handle(context.Context, interface{}) (interface{}, error) }
	GetWalletTransfers  interface{ Handle(context.Context, interface{}) (interface{}, error) }
	ListUserFriendships interface{ Handle(context.Context, interface{}) (interface{}, error) }
}

type App struct {
	CH CommandHandlers
	QH QueryHandlers
}

func (app *App) Run(addr string) error {
	r := routes(app)
	return r.Run(addr)
}

func routes(app *App) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	corsCfg := cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"*"},
		AllowHeaders:     []string{"*"},
		ExposeHeaders:    []string{"Content-Length", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}
	r.Use(cors.New(corsCfg))
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	v1 := r.Group("/v1")
	{
		v1.POST("/users", app.CreateUserHandler)
		v1.POST("/accounts", app.CreateAccountHandler)
		v1.POST("/transfers", app.CreateTransferHandler)
		v1.POST("/wallets/credit", app.CreditWalletHandler)
		v1.GET("/users", app.GetUserHandler)
		v1.GET("/wallets/:id", app.GetWalletHandler)
		v1.GET("/wallet_transfers/:wallet_id", app.GetWalletTransfersHandler)
		v1.GET("/wallets", app.GetUserWalletsHandler)
		v1.POST("/friendships", app.CreateFriendshipHandler)
		v1.GET("/friendships/:user_id", app.ListUserFriendshipsHandler)
	}

	return r

}
