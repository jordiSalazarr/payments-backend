package wallet

import "errors"

// Domain errors for Wallet aggregate
var (
	// ErrInvalidAmount is returned when an amount is negative or exceeds limits
	ErrInvalidAmount = errors.New("invalid amount")

	// ErrInsufficientBalance is returned when attempting to debit more than available balance
	ErrInsufficientBalance = errors.New("insufficient balance")

	// ErrInvalidTitle is returned when wallet title is empty or too long
	ErrInvalidTitle = errors.New("invalid title: must be 1-50 characters")

	// ErrInvalidUserId is returned when user ID is empty
	ErrInvalidUserId = errors.New("invalid user id: cannot be empty")

	// ErrCurrencyMismatch is returned when trying to credit/debit with different currency
	ErrCurrencyMismatch = errors.New("currency mismatch: operation currency must match wallet currency")

	// ErrWalletNotFound is returned when a wallet cannot be found
	ErrWalletNotFound = errors.New("wallet not found")
)
