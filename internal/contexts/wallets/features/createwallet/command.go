package createwallet

// Command represents the request to create a new wallet for a user.
type Command struct {
	UserId   string
	Title    string
	Currency string
	InitialBalance int64
}
