package domain

import "fmt"

// StreamIdentifier provides a consistent way to name event streams.
// It follows the pattern: "{aggregateType}:{aggregateID}"
//
// Example:
//
//	stream := domain.UserStream("123e4567-e89b-12d3-a456-426614174000")
//	// Returns StreamIdentifier that formats as "user:123e4567-e89b-12d3-a456-426614174000"
type StreamIdentifier struct {
	AggregateType string
	AggregateID   string
}

// NewStreamIdentifier creates a new StreamIdentifier with the given type and ID.
func NewStreamIdentifier(aggregateType, aggregateID string) StreamIdentifier {
	return StreamIdentifier{
		AggregateType: aggregateType,
		AggregateID:   aggregateID,
	}
}

// String returns the stream identifier in the format: "aggregateType:aggregateID"
func (s StreamIdentifier) String() string {
	return fmt.Sprintf("%s:%s", s.AggregateType, s.AggregateID)
}

// Convenience constructors for each aggregate type

// UserStream creates a stream identifier for a User aggregate
func UserStream(userID string) StreamIdentifier {
	return NewStreamIdentifier("user", userID)
}

// FriendshipStream creates a stream identifier for a Friendship aggregate
func FriendshipStream(friendshipID string) StreamIdentifier {
	return NewStreamIdentifier("friendship", friendshipID)
}

// WalletStream creates a stream identifier for a Wallet/Account aggregate
func WalletStream(walletID string) StreamIdentifier {
	return NewStreamIdentifier("wallet", walletID)
}

// AccountStream is an alias for WalletStream for backward compatibility
func AccountStream(accountID string) StreamIdentifier {
	return WalletStream(accountID)
}

// TransferStream creates a stream identifier for a Transfer aggregate
func TransferStream(transferID string) StreamIdentifier {
	return NewStreamIdentifier("transfer", transferID)
}
