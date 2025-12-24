package api

import (
	"log"

	"github.com/gin-gonic/gin"
	createwallet "payments.jordilaia.app/internal/contexts/wallets/features/createwallet"
	creditwallet "payments.jordilaia.app/internal/contexts/wallets/features/creditwallet"
	getwallet "payments.jordilaia.app/internal/contexts/wallets/features/getwallet"
	listwallets "payments.jordilaia.app/internal/contexts/wallets/features/listwallets"
)

// swagger:route POST /accounts wallet addAccount
// add a new account
// responses:
//
//	 500: ErrorResponse
//	400: ErrorResponse
//
// 201: SuccessRespWithoutData
// 201: SuccessRespWithoutData
func (app *App) CreateAccountHandler(c *gin.Context) {
	var cmd createwallet.Command
	if err := c.ShouldBindJSON(&cmd); err != nil {
		log.Printf("CreateAccountHandler: failed to bind JSON: %v", err)
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err := app.CH.CreateAccount.Handle(c.Request.Context(), cmd)
	if err != nil {
		log.Printf("CreateAccountHandler: failed to create account: %v", err)
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(202, gin.H{"message": "Account creation command accepted"})

}

// swagger:route GET /wallets wallet GetWallet
// responses:
//
//	500: ErrorResponse
//	200: SuccessRespWithoutData
func (app *App) GetWalletHandler(c *gin.Context) {
	accountId := c.Param("id")
	query := getwallet.Query{
		WalletId: accountId,
	}
	account, err := app.QH.GetAccount.Handle(c.Request.Context(), query)
	if err != nil {
		log.Printf("GetWalletHandler: failed to get wallet (id=%s): %v", accountId, err)
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, account)
}

// swagger:route POST /wallets/credit wallet creditWallet
// add a new credit to wallet
// responses:

// 400: ErrorResponse
// 500: ErrorResponse
// 200: SuccessRespWithoutData
func (app *App) CreditWalletHandler(c *gin.Context) {
	var cmd creditwallet.Command
	if err := c.ShouldBindJSON(&cmd); err != nil {
		log.Printf("CreditWalletHandler: failed to bind JSON: %v", err)
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err := app.CH.CreditWallet.Handle(c.Request.Context(), cmd)
	if err != nil {
		log.Printf("CreditWalletHandler: failed to credit wallet: %v", err)
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"status": "wallet credited"})
}

// swagger:route GET /wallets wallet getUserWallets
// Get wallets for a user
// responses:
//
//	500: ErrorResponse
//	200: SuccessRespWithoutData
func (app *App) GetUserWalletsHandler(c *gin.Context) {
	userID := c.Query("user_id")
	query := listwallets.Query{
		UserId: userID,
		Limit:  100,
		Offset: 0,
	}
	wallets, err := app.QH.GetUserWallets.Handle(c.Request.Context(), query)
	if err != nil {
		log.Printf("GetUserWalletsHandler: failed to get wallets for user (id=%s): %v", userID, err)
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, wallets)
}
