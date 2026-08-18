package domain

import "errors"

var (
	ErrNotFound          = errors.New("not found")
	ErrAlreadyExists     = errors.New("already exists")
	ErrConflict         = errors.New("conflict")
	ErrInvalidArgument  = errors.New("invalid argument")
	ErrInsufficientQuota = errors.New("insufficient quota")
	ErrStateInvalid     = errors.New("invalid state")
	ErrVersionMismatch  = errors.New("version mismatch")
	ErrOperationFailed  = errors.New("operation failed")
)
