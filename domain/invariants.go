package domain

import (
	"fmt"
	"time"
)

// CheckConservation verifies that total allocations cover active reservations and consumptions.
func CheckConservation(pool *QuotaPool, versions []*QuotaVersion, activeRes []*Reservation, consumed []*ConsumptionBatch) error {
	var totalAllocated int64
	for _, v := range versions {
		if v.Status == QuotaVersionActive {
			totalAllocated += v.Limit
		}
	}
	consumedByReservation := make(map[string]int64)
	var totalConsumed int64
	for _, c := range consumed {
		consumedByReservation[c.ReservationID] += c.Amount
		totalConsumed += c.Amount
	}
	var totalReserved int64
	for _, r := range activeRes {
		if r.Status == ReservationActive || r.Status == ReservationPartiallyConsumed || r.Status == ReservationRenewed {
			used := consumedByReservation[r.ID]
			if used > r.Amount {
				return fmt.Errorf("%w: reservation %s consumed %d > amount %d", ErrConservationViolation, r.ID, used, r.Amount)
			}
			totalReserved += r.Amount - used
		}
	}
	if totalReserved+totalConsumed > totalAllocated {
		return fmt.Errorf("%w: reserved+consumed (%d) > allocated (%d)", ErrConservationViolation, totalReserved+totalConsumed, totalAllocated)
	}
	return nil
}

// EnsureReservationNotExpired returns ErrReservationExpired if the reservation has expired.
func EnsureReservationNotExpired(r *Reservation, now time.Time) error {
	if r.ExpiresAt.Before(now) {
		return ErrReservationExpired
	}
	return nil
}
