package createtransfer

// Command represents the request to create a new transfer
type Command struct {
	Name         string
	Description  string
	Category     string
	FromWalletID string
	ToWalletID   string
	Amount       int
	Currency     string
	Direction    string
}
