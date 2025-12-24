package friendship_test

import (
	"testing"

	"payments.jordilaia.app/internal/contexts/users/domain/friendship"
)

func TestNewFriendship(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		userID    string
		friendID  string
		wantErr   error
		checkFunc func(*testing.T, *friendship.Friendship)
	}{
		{
			name:     "valid friendship creation",
			id:       "friendship-123",
			userID:   "user-1",
			friendID: "user-2",
			wantErr:  nil,
			checkFunc: func(t *testing.T, f *friendship.Friendship) {
				if f.ID() != "friendship-123" {
					t.Errorf("expected ID friendship-123, got %s", f.ID())
				}
				if f.Status() != friendship.StatusPending {
					t.Errorf("expected status Pending, got %s", f.Status())
				}
				if !f.IsPending() {
					t.Error("expected IsPending() to be true")
				}
				// Check that event was recorded
				events := f.GetChanges()
				if len(events) != 1 {
					t.Errorf("expected 1 event, got %d", len(events))
				}
			},
		},
		{
			name:     "cannot befriend yourself",
			id:       "friendship-123",
			userID:   "user-1",
			friendID: "user-1",
			wantErr:  friendship.ErrCannotBefriendSelf,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := friendship.NewFriendship(tt.id, tt.userID, tt.friendID)

			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.checkFunc != nil {
				tt.checkFunc(t, f)
			}
		})
	}
}

func TestFriendship_Accept(t *testing.T) {
	tests := []struct {
		name      string
		setupFunc func() *friendship.Friendship
		wantErr   error
		checkFunc func(*testing.T, *friendship.Friendship)
	}{
		{
			name: "accept pending friendship",
			setupFunc: func() *friendship.Friendship {
				f, _ := friendship.NewFriendship("f-1", "user-1", "user-2")
				f.ClearChanges() // Clear creation event
				return f
			},
			wantErr: nil,
			checkFunc: func(t *testing.T, f *friendship.Friendship) {
				if !f.IsAccepted() {
					t.Error("expected friendship to be accepted")
				}
				if f.Status() != friendship.StatusAccepted {
					t.Errorf("expected status Accepted, got %s", f.Status())
				}
				// Check event was recorded
				events := f.GetChanges()
				if len(events) != 1 {
					t.Errorf("expected 1 event, got %d", len(events))
				}
			},
		},
		{
			name: "cannot accept non-pending friendship",
			setupFunc: func() *friendship.Friendship {
				f, _ := friendship.NewFriendship("f-1", "user-1", "user-2")
				_ = f.Accept()
				f.ClearChanges()
				return f
			},
			wantErr: friendship.ErrCannotAcceptNonPendingFriendship,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := tt.setupFunc()
			err := f.Accept()

			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.checkFunc != nil {
				tt.checkFunc(t, f)
			}
		})
	}
}

func TestFriendship_Revoke(t *testing.T) {
	tests := []struct {
		name      string
		setupFunc func() *friendship.Friendship
		wantErr   error
		checkFunc func(*testing.T, *friendship.Friendship)
	}{
		{
			name: "revoke accepted friendship",
			setupFunc: func() *friendship.Friendship {
				f, _ := friendship.NewFriendship("f-1", "user-1", "user-2")
				_ = f.Accept()
				f.ClearChanges()
				return f
			},
			wantErr: nil,
			checkFunc: func(t *testing.T, f *friendship.Friendship) {
				if !f.IsRevoked() {
					t.Error("expected friendship to be revoked")
				}
				if f.Status() != friendship.StatusRevoked {
					t.Errorf("expected status Revoked, got %s", f.Status())
				}
				events := f.GetChanges()
				if len(events) != 1 {
					t.Errorf("expected 1 event, got %d", len(events))
				}
			},
		},
		{
			name: "cannot revoke non-accepted friendship",
			setupFunc: func() *friendship.Friendship {
				f, _ := friendship.NewFriendship("f-1", "user-1", "user-2")
				f.ClearChanges()
				return f
			},
			wantErr: friendship.ErrCannotRevokeNonAcceptedFriendship,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := tt.setupFunc()
			err := f.Revoke()

			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.checkFunc != nil {
				tt.checkFunc(t, f)
			}
		})
	}
}

func TestFriendship_EventSourcing(t *testing.T) {
	t.Run("aggregate records events correctly", func(t *testing.T) {
		// Create friendship
		f, err := friendship.NewFriendship("f-1", "user-1", "user-2")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Should have creation event
		events := f.PullChanges()
		if len(events) != 1 {
			t.Fatalf("expected 1 event after creation, got %d", len(events))
		}

		// Accept friendship
		err = f.Accept()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Should have acceptance event
		events = f.PullChanges()
		if len(events) != 1 {
			t.Fatalf("expected 1 event after accept, got %d", len(events))
		}

		// Revoke friendship
		err = f.Revoke()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Should have revoked event
		events = f.PullChanges()
		if len(events) != 1 {
			t.Fatalf("expected 1 event after revoke, got %d", len(events))
		}
	})

	t.Run("PullChanges clears events", func(t *testing.T) {
		f, _ := friendship.NewFriendship("f-1", "user-1", "user-2")

		// Pull events
		events1 := f.PullChanges()
		if len(events1) == 0 {
			t.Fatal("expected events after creation")
		}

		// Pull again - should be empty
		events2 := f.PullChanges()
		if len(events2) != 0 {
			t.Errorf("expected no events after PullChanges, got %d", len(events2))
		}
	})
}
