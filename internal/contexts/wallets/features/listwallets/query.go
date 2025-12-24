package listwallets

// Query represents the request to list wallets with optional filtering.
type Query struct {
	UserId string
	Limit  int
	Offset int
}
