package api

import (
	"github.com/gin-gonic/gin"
	"payments.jordilaia.app/internal/contexts/transfers/features/createtransfer"
)

// swagger:route POST /transfers	Transfer AddTransfer
// add a new transfer
// responses:
// 400: ErrorResponse
//
//	500: ErrorResponse
//	201: SuccessRespWithoutData
func (app *App) CreateTransferHandler(c *gin.Context) {
	var cmd createtransfer.Command
	if err := c.ShouldBindJSON(&cmd); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err := app.CH.CreateTransfer.Handle(c.Request.Context(), cmd)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, gin.H{"status": "transfer created"})

}

// swagger:route GET /wallet_transfers/:wallet_id wallet GetWalletTransfers
// get wallet transfers
// responses:
//
//	500: ErrorResponse
//	200: SuccessRespWithoutData
func (app *App) GetWalletTransfersHandler(c *gin.Context) {
	walletID := c.Param("wallet_id")
	// NOTE: GetWalletTransfers query handler uses listwallets.Query in main.go
	// This handler delegates to the main.go wiring
	transfers, err := app.QH.GetWalletTransfers.Handle(c.Request.Context(), struct{ ID string }{ID: walletID})
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, transfers)
}
