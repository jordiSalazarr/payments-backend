package listwallets

import "time"

// WalletDTO represents a wallet in the list response.
type WalletDTO struct {
	ID        string    `json:"id"`
	UserId    string    `json:"userId"`
	Title     string    `json:"title"`
	Balance   int64     `json:"balance"`
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// DTO represents the list of wallets returned to the client.
type DTO struct {
	Wallets []WalletDTO `json:"wallets"`
	Total   int         `json:"total"`
}
