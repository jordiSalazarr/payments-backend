package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"payments.jordilaia.app/internal/contexts/users/features/listfriendships"
)

// FriendshipReadRepository implements the read repository for Friendship queries
type FriendshipReadRepository struct {
	db *sql.DB
}

// NewFriendshipReadRepository creates a new Friendship read repository
func NewFriendshipReadRepository(db *sql.DB) *FriendshipReadRepository {
	return &FriendshipReadRepository{db: db}
}

// ListByUserID retrieves friendships for a user with optional filtering
func (r *FriendshipReadRepository) ListByUserID(ctx context.Context, userID string, filter *listfriendships.Filter) ([]*listfriendships.FriendshipDTO, error) {
	// Build base query
	query := `
		SELECT id, user_id, friend_id, status, created_at, updated_at
		FROM friendships_read
		WHERE (user_id = $1 OR friend_id = $1)
	`
	args := []interface{}{userID}
	argIndex := 2

	// Add status filter if specified
	if filter != nil && filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, *filter.Status)
		argIndex++
	}

	// Add ordering
	query += " ORDER BY created_at DESC"

	// Add limit if specified
	if filter != nil && filter.Limit != nil {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, *filter.Limit)
		argIndex++
	}

	// Add offset if specified
	if filter != nil && filter.Offset != nil {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, *filter.Offset)
		argIndex++
	}

	// Execute query
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Scan results
	var friendships []*listfriendships.FriendshipDTO
	for rows.Next() {
		var f listfriendships.FriendshipDTO
		err := rows.Scan(
			&f.ID,
			&f.UserID,
			&f.FriendID,
			&f.Status,
			&f.CreatedAt,
			&f.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		friendships = append(friendships, &f)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return friendships, nil
}

// GetByID retrieves a single friendship by ID
func (r *FriendshipReadRepository) GetByID(ctx context.Context, friendshipID string) (*listfriendships.FriendshipDTO, error) {
	var f listfriendships.FriendshipDTO
	query := `
		SELECT id, user_id, friend_id, status, created_at, updated_at
		FROM friendships_read
		WHERE id = $1
	`
	err := r.db.QueryRowContext(ctx, query, friendshipID).Scan(
		&f.ID,
		&f.UserID,
		&f.FriendID,
		&f.Status,
		&f.CreatedAt,
		&f.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, listfriendships.ErrUserIDRequired // Or create a specific error
		}
		return nil, err
	}

	return &f, nil
}

// buildWhereClause is a helper to safely build WHERE clauses
func buildWhereClause(conditions []string) string {
	if len(conditions) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(conditions, " AND ")
}
