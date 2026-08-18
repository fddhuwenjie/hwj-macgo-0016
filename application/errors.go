package application

import "errors"

var (
	ErrTransactionFailed = errors.New("transaction failed")
	ErrCancelled         = errors.New("operation cancelled")
)
