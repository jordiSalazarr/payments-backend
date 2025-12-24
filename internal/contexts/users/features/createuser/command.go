package createuser

// Command represents a request to create a new user
type Command struct {
	Name     string
	Email    string
	Password string
}

// NewCommand creates a new CreateUser command
func NewCommand(name, email, password string) Command {
	return Command{
		Name:     name,
		Email:    email,
		Password: password,
	}
}
