package domain

import (
	"fmt"
	"time"
)

// IdempotencyKey represents a scoped idempotency key.
type IdempotencyKey struct {
	TenantID    string
	PoolID      string
	OperationHash string
}

// NewIdempotencyKey creates a key from tenant, pool and operation summary.
func NewIdempotencyKey(tenantID, poolID, operation string) IdempotencyKey {
	return IdempotencyKey{
		TenantID:      tenantID,
		PoolID:        poolID,
		OperationHash: operation,
	}
}

// String returns a string representation.
func (k IdempotencyKey) String() string {
	return fmt.Sprintf("%s:%s:%s", k.TenantID, k.PoolID, k.OperationHash)
}

// SortOrder defines sorting direction.
type SortOrder int

const (
	SortAsc SortOrder = iota
	SortDesc
)

type ReservationSummary struct {
	ReservationID string
	Amount        int64
	Consumed      int64
	Remaining     int64
	Status        ReservationStatus
	ExpiresAt     time.Time
	Urgency       int
}
