package application

import (
	"time"

	"quota-engine/domain"
)

// CreateReservationCommand carries data to create a reservation.
type CreateReservationCommand struct {
	TenantID       string
	PoolID         string
	Amount         int64
	ExpiresAt      time.Time
	IdempotencyKey string
}

// ConsumeCommand carries data to consume quota.
type ConsumeCommand struct {
	TenantID       string
	PoolID         string
	ReservationID  string
	Amount         int64
	IdempotencyKey string
}

// ReleaseCommand carries data to release a reservation.
type ReleaseCommand struct {
	TenantID      string
	PoolID        string
	ReservationID string
}

// RenewCommand carries data to renew a reservation.
type RenewCommand struct {
	TenantID       string
	PoolID         string
	ReservationID  string
	NewExpiresAt   time.Time
	IdempotencyKey string
}

// SettleCommand carries data to settle a reservation.
type SettleCommand struct {
	TenantID       string
	PoolID         string
	ReservationID  string
	Type           domain.SettlementType
	Amount         int64
	IdempotencyKey string
}

// BatchAllocateCommand carries a batch allocation request.
type BatchAllocateCommand struct {
	TenantID string
	Items    []AllocationItem
}

// AllocationItem is a single allocation item in a batch.
type AllocationItem struct {
	PoolID string
	Amount int64
	Reason string
}
