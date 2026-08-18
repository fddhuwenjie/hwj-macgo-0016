package domain

import (
	"time"

	"quota-engine/internal/clockidcodec"
)

// Release records a release of a reservation.
type Release struct {
	ID            string
	ReservationID string
	TenantID      string
	PoolID        string
	Amount        int64
	ReleasedAt    time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Version       int
}

// NewRelease creates a new release.
func NewRelease(reservationID, tenantID, poolID string, amount int64, clock clockidcodec.Clock) *Release {
	now := clock.Now()
	return &Release{
		ID:            clockidcodec.NewID("rel"),
		ReservationID: reservationID,
		TenantID:      tenantID,
		PoolID:        poolID,
		Amount:        amount,
		ReleasedAt:    now,
		CreatedAt:     now,
		UpdatedAt:     now,
		Version:       1,
	}
}

// Copy returns a deep copy.
func (r *Release) Copy() *Release {
	cp := *r
	return &cp
}
