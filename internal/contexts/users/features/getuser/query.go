package getuser

// Query represents a request to get user by email
type Query struct {
	Email string
}

// NewQuery creates a new GetUser query
func NewQuery(email string) Query {
	return Query{
		Email: email,
	}
}
