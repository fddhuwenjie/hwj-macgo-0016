package query

import (
	"time"

	"quota-ledger/internal/domain"
)

func urgencyScore(r *domain.Reservation, now time.Time) int {
	score := 1000
	if r.ExpiresAt != nil {
		d := r.ExpiresAt.Sub(now)
		if d < 0 {
			score = 0
		} else {
			score = int(d.Seconds())
		}
	}
	if r.State == domain.ReservationPartiallyConsumed {
		score -= 100
	}
	return score
}
