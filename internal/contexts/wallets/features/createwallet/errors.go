package createwallet

import "errors"

var (
	// ErrWalletAlreadyExists is returned when trying to create a wallet for a user who already has one
	ErrWalletAlreadyExists = errors.New("wallet already exists for this user")
)
