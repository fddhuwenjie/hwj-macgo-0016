package domain

import (
	"time"

	"quota-engine/internal/clockidcodec"
)

// Reservation represents a reservation of quota.
type Reservation struct {
	ID          string
	TenantID    string
	PoolID      string
	Amount      int64
	Status      ReservationStatus
	ExpiresAt   time.Time
	IdempotencyKey string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Version     int
}

// ReservationStatus defines the lifecycle states.
type ReservationStatus string

const (
	ReservationPending           ReservationStatus = "pending"
	ReservationActive            ReservationStatus = "active"
	ReservationPartiallyConsumed ReservationStatus = "partially_consumed"
	ReservationRenewed           ReservationStatus = "renewed"
	ReservationReleased          ReservationStatus = "released"
	ReservationExpired           ReservationStatus = "expired"
	ReservationSettled           ReservationStatus = "settled"
)

// NewReservation creates a new reservation in pending state.
func NewReservation(tenantID, poolID string, amount int64, expiresAt time.Time, idempotencyKey string, clock clockidcodec.Clock) *Reservation {
	now := clock.Now()
	return &Reservation{
		ID:             clockidcodec.NewID("res"),
		TenantID:       tenantID,
		PoolID:         poolID,
		Amount:         amount,
		Status:         ReservationPending,
		ExpiresAt:      expiresAt,
		IdempotencyKey: idempotencyKey,
		CreatedAt:      now,
		UpdatedAt:      now,
		Version:        1,
	}
}

// Copy returns a deep copy.
func (r *Reservation) Copy() *Reservation {
	cp := *r
	return &cp
}

// Transition validates and performs a state transition.
func (r *Reservation) Transition(target ReservationStatus) error {
	valid := false
	switch r.Status {
	case ReservationPending:
		valid = target == ReservationActive || target == ReservationReleased || target == ReservationExpired
	case ReservationActive:
		valid = target == ReservationPartiallyConsumed || target == ReservationReleased || target == ReservationExpired || target == ReservationRenewed || target == ReservationSettled
	case ReservationPartiallyConsumed:
		valid = target == ReservationReleased || target == ReservationExpired || target == ReservationSettled || target == ReservationRenewed
	case ReservationRenewed:
		valid = target == ReservationPartiallyConsumed || target == ReservationReleased || target == ReservationExpired || target == ReservationSettled
	case ReservationReleased, ReservationExpired, ReservationSettled:
		valid = false // terminal states
	}
	if !valid {
		return ErrInvalidStateTransition
	}
	r.Status = target
	return nil
}
