package internal

import "errors"

var (
	ErrNoPrivateKey    = errors.New("no private key provided")
	ErrNoDApp          = errors.New("no DApp address was provided")
	ErrInvalidFunction = errors.New("invalid function name")
)
