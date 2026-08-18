package domain

import "errors"

var (
	ErrNotFound               = errors.New("not found")
	ErrAlreadyExists          = errors.New("already exists")
	ErrInvalidArgument        = errors.New("invalid argument")
	ErrInsufficientQuota      = errors.New("insufficient quota")
	ErrReservationExpired     = errors.New("reservation expired")
	ErrReservationNotActive   = errors.New("reservation not active")
	ErrInvalidStateTransition = errors.New("invalid state transition")
	ErrOptimisticLock         = errors.New("optimistic lock conflict")
	ErrIdempotencyConflict    = errors.New("idempotency key conflict")
	ErrConservationViolation  = errors.New("conservation violation")
)
