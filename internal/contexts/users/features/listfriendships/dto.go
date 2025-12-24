package listfriendships

import "time"

// FriendshipDTO is the read model for friendship queries
type FriendshipDTO struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	FriendID  string    `json:"friend_id"`
	Status    string    `json:"status"` // "pending", "accepted", "revoked"
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
