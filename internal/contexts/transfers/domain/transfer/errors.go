package transfer

import "errors"

var (
	// Validation errors
	ErrInvalidName        = errors.New("transfer name cannot be empty")
	ErrInvalidDescription = errors.New("transfer description cannot be empty")
	ErrInvalidCategory    = errors.New("invalid transfer category")
	ErrInvalidAmount      = errors.New("transfer amount must be positive and less than 10000000")
	ErrInvalidFromWallet  = errors.New("from wallet ID cannot be empty")
	ErrInvalidToWallet    = errors.New("to wallet ID cannot be empty")
	ErrSameWallet         = errors.New("cannot transfer to the same wallet")

	// Business rule errors
	ErrTransferAlreadyCompleted = errors.New("transfer is already completed")
	ErrCannotCompleteFailedTransfer = errors.New("cannot complete a failed transfer")
	ErrInvalidStatusTransition = errors.New("invalid status transition")
)
