package api

import (
	"github.com/gin-gonic/gin"
	"payments.jordilaia.app/internal/contexts/users/features/createfriendship"
)

func (app *App) CreateFriendshipHandler(c *gin.Context) {
	var req struct {
		UserID   string `json:"user_id"`
		FriendID string `json:"friend_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	cmd := createfriendship.Command{
		UserID:   req.UserID,
		FriendID: req.FriendID,
	}
	err := app.CH.CreateFriendship.Handle(c.Request.Context(), cmd)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, gin.H{"status": "friendship created"})

}
