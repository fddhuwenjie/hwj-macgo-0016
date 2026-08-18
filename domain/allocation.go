package domain

import (
	"time"

	"quota-engine/internal/clockidcodec"
)

// Allocation represents an allocation of quota to a pool.
type Allocation struct {
	ID         string
	TenantID   string
	PoolID     string
	Amount     int64
	Reason     string
	AllocatedAt time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Version    int
}

// NewAllocation creates a new allocation.
func NewAllocation(tenantID, poolID string, amount int64, reason string, clock clockidcodec.Clock) *Allocation {
	now := clock.Now()
	return &Allocation{
		ID:          clockidcodec.NewID("alloc"),
		TenantID:    tenantID,
		PoolID:      poolID,
		Amount:      amount,
		Reason:      reason,
		AllocatedAt: now,
		CreatedAt:   now,
		UpdatedAt:   now,
		Version:     1,
	}
}

// Copy returns a deep copy.
func (a *Allocation) Copy() *Allocation {
	cp := *a
	return &cp
}
