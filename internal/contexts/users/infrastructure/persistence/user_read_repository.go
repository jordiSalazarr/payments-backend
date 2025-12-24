package persistence

import (
	"context"
	"database/sql"

	"payments.jordilaia.app/internal/contexts/users/features/getuser"
)

// UserReadRepository implements the read repository for User queries.
// It queries the users_read projection table and returns DTOs.
// Following CQRS, this is separate from the write repository.
type UserReadRepository struct {
	db *sql.DB
}

// NewUserReadRepository creates a new User read repository
func NewUserReadRepository(db *sql.DB) *UserReadRepository {
	return &UserReadRepository{db: db}
}

// GetByEmail retrieves a user DTO by email from the read model
func (r *UserReadRepository) GetByEmail(ctx context.Context, email string) (*getuser.UserDTO, error) {
	var user getuser.UserDTO
	query := `
		SELECT id, name, mail as email, created_at, updated_at
		FROM users_read
		WHERE mail = $1
	`
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, getuser.ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}

// GetByID retrieves a user DTO by ID from the read model
func (r *UserReadRepository) GetByID(ctx context.Context, id string) (*getuser.UserDTO, error) {
	var user getuser.UserDTO
	query := `
		SELECT id, name, mail as email, created_at, updated_at
		FROM users_read
		WHERE id = $1
	`
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, getuser.ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}
