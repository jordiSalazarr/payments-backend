package api

import (
	"github.com/gin-gonic/gin"
	"payments.jordilaia.app/internal/contexts/users/features/listfriendships"
)

// swagger:route GET /friendships/:user_id friendship ListUserFriendships
// list friendships for a user
// responses:
//
//	400: ErrorResponse
//	500: ErrorResponse
//	200: SuccessRespWithoutData
func (app *App) ListUserFriendshipsHandler(c *gin.Context) {
	userID := c.Param("user_id")
	if userID == "" {
		c.JSON(400, gin.H{"error": "invalid user ID"})
		return
	}

	req := listfriendships.Query{
		UserID: userID,
	}

	status := c.Query("status")
	if status != "" {
		req.Status = &status
	}

	result, err := app.QH.ListUserFriendships.Handle(c.Request.Context(), req)
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to list user friendships"})
		return
	}

	c.JSON(200, result)
}
