package createuser_test

import (
	"context"
	"errors"
	"testing"

	"payments.jordilaia.app/internal/contexts/users/domain/user"
	"payments.jordilaia.app/internal/contexts/users/features/createuser"
	"payments.jordilaia.app/internal/shared/domain"
	"payments.jordilaia.app/internal/shared/domain/valueobjects"
)

// Mock EventStore
type mockEventStore struct {
	appendFunc func(ctx context.Context, streamID string, events []domain.DomainEvent) error
}

func (m *mockEventStore) Append(ctx context.Context, streamID string, events []domain.DomainEvent) error {
	if m.appendFunc != nil {
		return m.appendFunc(ctx, streamID, events)
	}
	return nil
}

func (m *mockEventStore) Load(ctx context.Context, streamID string) ([]domain.DomainEvent, error) {
	return nil, nil
}

// Mock UserRepository
type mockUserRepository struct {
	existsByEmailFunc func(ctx context.Context, email string) (bool, error)
}

func (m *mockUserRepository) Save(ctx context.Context, u *user.User) error {
	return nil
}

func (m *mockUserRepository) Load(ctx context.Context, userID string) (*user.User, error) {
	return nil, nil
}

func (m *mockUserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	if m.existsByEmailFunc != nil {
		return m.existsByEmailFunc(ctx, email)
	}
	return false, nil
}

func TestCreateUserHandler_Handle(t *testing.T) {
	tests := []struct {
		name           string
		command        createuser.Command
		mockSetup      func() (*mockEventStore, *mockUserRepository)
		wantErr        error
		checkEventFunc func(*testing.T, []domain.DomainEvent)
	}{
		{
			name: "successful user creation",
			command: createuser.Command{
				Name:     "John Doe",
				Email:    "john@example.com",
				Password: "password123",
			},
			mockSetup: func() (*mockEventStore, *mockUserRepository) {
				eventStore := &mockEventStore{
					appendFunc: func(ctx context.Context, streamID string, events []domain.DomainEvent) error {
						return nil
					},
				}
				userRepo := &mockUserRepository{
					existsByEmailFunc: func(ctx context.Context, email string) (bool, error) {
						return false, nil // Email doesn't exist
					},
				}
				return eventStore, userRepo
			},
			wantErr: nil,
		},
		{
			name: "email already exists",
			command: createuser.Command{
				Name:     "John Doe",
				Email:    "existing@example.com",
				Password: "password123",
			},
			mockSetup: func() (*mockEventStore, *mockUserRepository) {
				eventStore := &mockEventStore{}
				userRepo := &mockUserRepository{
					existsByEmailFunc: func(ctx context.Context, email string) (bool, error) {
						return true, nil // Email exists
					},
				}
				return eventStore, userRepo
			},
			wantErr: user.ErrEmailAlreadyExists,
		},
		{
			name: "missing name",
			command: createuser.Command{
				Name:     "",
				Email:    "john@example.com",
				Password: "password123",
			},
			mockSetup: func() (*mockEventStore, *mockUserRepository) {
				return &mockEventStore{}, &mockUserRepository{}
			},
			wantErr: createuser.ErrNameRequired,
		},
		{
			name: "missing email",
			command: createuser.Command{
				Name:     "John Doe",
				Email:    "",
				Password: "password123",
			},
			mockSetup: func() (*mockEventStore, *mockUserRepository) {
				return &mockEventStore{}, &mockUserRepository{}
			},
			wantErr: createuser.ErrEmailRequired,
		},
		{
			name: "missing password",
			command: createuser.Command{
				Name:     "John Doe",
				Email:    "john@example.com",
				Password: "",
			},
			mockSetup: func() (*mockEventStore, *mockUserRepository) {
				return &mockEventStore{}, &mockUserRepository{}
			},
			wantErr: createuser.ErrPasswordRequired,
		},
		{
			name: "invalid email format",
			command: createuser.Command{
				Name:     "John Doe",
				Email:    "invalid-email",
				Password: "password123",
			},
			mockSetup: func() (*mockEventStore, *mockUserRepository) {
				eventStore := &mockEventStore{}
				userRepo := &mockUserRepository{
					existsByEmailFunc: func(ctx context.Context, email string) (bool, error) {
						return false, nil
					},
				}
				return eventStore, userRepo
			},
			wantErr: valueobjects.ErrInvalidEmail,
		},
		{
			name: "event store error",
			command: createuser.Command{
				Name:     "John Doe",
				Email:    "john@example.com",
				Password: "password123",
			},
			mockSetup: func() (*mockEventStore, *mockUserRepository) {
				eventStore := &mockEventStore{
					appendFunc: func(ctx context.Context, streamID string, events []domain.DomainEvent) error {
						return errors.New("event store connection failed")
					},
				}
				userRepo := &mockUserRepository{
					existsByEmailFunc: func(ctx context.Context, email string) (bool, error) {
						return false, nil
					},
				}
				return eventStore, userRepo
			},
			wantErr: errors.New("event store connection failed"),
		},
		{
			name: "repository error checking email",
			command: createuser.Command{
				Name:     "John Doe",
				Email:    "john@example.com",
				Password: "password123",
			},
			mockSetup: func() (*mockEventStore, *mockUserRepository) {
				eventStore := &mockEventStore{}
				userRepo := &mockUserRepository{
					existsByEmailFunc: func(ctx context.Context, email string) (bool, error) {
						return false, errors.New("database connection failed")
					},
				}
				return eventStore, userRepo
			},
			wantErr: errors.New("database connection failed"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			eventStore, userRepo := tt.mockSetup()
			handler := createuser.NewHandler(eventStore, userRepo)

			// Execute
			err := handler.Handle(context.Background(), tt.command)

			// Assert error
			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tt.wantErr)
				}
				if err.Error() != tt.wantErr.Error() {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestCreateUserHandler_CQRS_Compliance(t *testing.T) {
	t.Run("handler returns only error, no data", func(t *testing.T) {
		eventStore := &mockEventStore{
			appendFunc: func(ctx context.Context, streamID string, events []domain.DomainEvent) error {
				return nil
			},
		}
		userRepo := &mockUserRepository{
			existsByEmailFunc: func(ctx context.Context, email string) (bool, error) {
				return false, nil
			},
		}

		handler := createuser.NewHandler(eventStore, userRepo)
		cmd := createuser.Command{
			Name:     "John Doe",
			Email:    "john@example.com",
			Password: "password123",
		}

		// CQRS: Commands should return only error, never data
		err := handler.Handle(context.Background(), cmd)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Success: handler returns nil error and no data (CQRS compliant)
	})
}
