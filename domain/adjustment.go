package domain

import (
	"time"

	"quota-engine/internal/clockidcodec"
)

// AdjustmentRecord represents a manual adjustment to the ledger.
type AdjustmentRecord struct {
	ID        string
	TenantID  string
	PoolID    string
	Amount    int64
	Reason    string
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int
}

// NewAdjustmentRecord creates an adjustment record.
func NewAdjustmentRecord(tenantID, poolID string, amount int64, reason string, clock clockidcodec.Clock) *AdjustmentRecord {
	now := clock.Now()
	return &AdjustmentRecord{
		ID:        clockidcodec.NewID("adj"),
		TenantID:  tenantID,
		PoolID:    poolID,
		Amount:    amount,
		Reason:    reason,
		CreatedAt: now,
		UpdatedAt: now,
		Version:   1,
	}
}

// Copy returns a deep copy.
func (a *AdjustmentRecord) Copy() *AdjustmentRecord {
	cp := *a
	return &cp
}
