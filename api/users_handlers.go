package api

import (
	"github.com/gin-gonic/gin"
	createuser "payments.jordilaia.app/internal/contexts/users/features/createuser"
	getuser "payments.jordilaia.app/internal/contexts/users/features/getuser"
)

// swagger:route POST /users user add user
// add a new user
// responses:
//
// 201: SuccessRespWithoutData
// 400: ErrorResponse
// 500: ErrorResponse
func (app *App) CreateUserHandler(c *gin.Context) {
	var cmd createuser.Command
	if err := c.ShouldBindJSON(&cmd); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err := app.CH.CreateUser.Handle(c.Request.Context(), cmd)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, gin.H{"status": "user created"})
}

// swagger:route GET /users user GetUser
// get user details
// responses:
// 404: ErrorResponse
// 400: ErrorResponse
//
//	500: ErrorResponse
//	200: SuccessRespWithoutData
func (app *App) GetUserHandler(c *gin.Context) {
	mail := c.Query("mail")
	if mail == "" {
		c.JSON(400, gin.H{"error": "mail query parameter is required"})
		return
	}
	query := getuser.Query{Email: mail}
	result, err := app.QH.GetUser.Handle(c.Request.Context(), query)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if result == nil {
		c.JSON(404, gin.H{"error": "user not found"})
		return
	}
	user := result.(*getuser.UserDTO)
	c.JSON(200, gin.H{
		"id":         user.ID,
		"name":       user.Name,
		"email":      user.Email,
		"created_at": user.CreatedAt,
		"updated_at": user.UpdatedAt,
	})
}
