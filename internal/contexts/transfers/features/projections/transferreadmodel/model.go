package transferreadmodel

import "time"

// Model represents the transfer read model (projection)
// This is optimized for queries and separate from the write model (aggregate)
type Model struct {
	ID           string
	Name         string
	Description  string
	Category     string
	Amount       int64
	Currency     string
	FromWalletID string
	ToWalletID   string
	Status       string
	Direction    string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	CompletedAt  *time.Time
}
