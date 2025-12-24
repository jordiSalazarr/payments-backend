package getwallet

import "time"

// DTO represents the wallet data returned to the client.
// This is a denormalized read model for query optimization.
type DTO struct {
	ID        string    `json:"id"`
	UserId    string    `json:"userId"`
	Title     string    `json:"title"`
	Balance   int64     `json:"balance"`
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
