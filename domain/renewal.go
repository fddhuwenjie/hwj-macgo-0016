package domain

import (
	"time"

	"quota-engine/internal/clockidcodec"
)

// Renewal records a renewal of a reservation.
type Renewal struct {
	ID            string
	ReservationID string
	TenantID      string
	PoolID        string
	NewExpiresAt  time.Time
	RenewedAt     time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Version       int
}

// NewRenewal creates a renewal.
func NewRenewal(reservationID, tenantID, poolID string, newExpiresAt time.Time, clock clockidcodec.Clock) *Renewal {
	now := clock.Now()
	return &Renewal{
		ID:            clockidcodec.NewID("ren"),
		ReservationID: reservationID,
		TenantID:      tenantID,
		PoolID:        poolID,
		NewExpiresAt:  newExpiresAt,
		RenewedAt:     now,
		CreatedAt:     now,
		UpdatedAt:     now,
		Version:       1,
	}
}

// Copy returns a deep copy.
func (r *Renewal) Copy() *Renewal {
	cp := *r
	return &cp
}
