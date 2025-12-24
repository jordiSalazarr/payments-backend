package getuser

import "time"

// UserDTO is the read model optimized for GetUser query response.
// It contains only the data needed for display, following CQRS principles.
// This is separate from the domain User aggregate.
type UserDTO struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
