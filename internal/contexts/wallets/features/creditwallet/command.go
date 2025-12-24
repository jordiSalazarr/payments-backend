package creditwallet

// Command represents the request to add money to a wallet.
type Command struct {
	WalletId   string
	Amount     int64
	Currency   string
	TransferId string
}
