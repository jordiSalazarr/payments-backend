package getwallet

import "errors"

var (
	// ErrWalletNotFound is returned when a wallet cannot be found in the read model
	ErrWalletNotFound = errors.New("wallet not found")
)
