package domain

import (
	"time"

	"quota-engine/internal/clockidcodec"
)

// ConsumptionBatch represents a batch consumption action against a reservation.
type ConsumptionBatch struct {
	ID             string
	ReservationID  string
	TenantID       string
	PoolID         string
	Amount         int64
	IdempotencyKey string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Version        int
}

// NewConsumptionBatch creates a new consumption batch.
func NewConsumptionBatch(reservationID, tenantID, poolID string, amount int64, idempotencyKey string, clock clockidcodec.Clock) *ConsumptionBatch {
	now := clock.Now()
	return &ConsumptionBatch{
		ID:             clockidcodec.NewID("cons"),
		ReservationID:  reservationID,
		TenantID:       tenantID,
		PoolID:         poolID,
		Amount:         amount,
		IdempotencyKey: idempotencyKey,
		CreatedAt:      now,
		UpdatedAt:      now,
		Version:        1,
	}
}

// Copy returns a deep copy.
func (c *ConsumptionBatch) Copy() *ConsumptionBatch {
	cp := *c
	return &cp
}
