package debitwallet

// Command represents the request to remove money from a wallet.
type Command struct {
	WalletId   string
	Amount     int64
	Currency   string
	TransferId string
}
