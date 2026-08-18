package scheduler

import (
	"context"
	"time"

	"quota-ledger/internal/domain"
	"quota-ledger/internal/repository"
)

// ExpiryReaper 到期回收器
type ExpiryReaper struct {
	store *repository.FileStore
}

func (e *ExpiryReaper) ReapExpired(ctx context.Context, now time.Time) error {
	reservations, err := e.store.GetAllReservations(ctx, "")
	if err != nil {
		return err
	}
	for _, res := range reservations {
		if res.ExpiresAt != nil && res.ExpiresAt.Before(now) {
			switch res.State {
			case domain.ReservationActive, domain.ReservationPartiallyConsumed, domain.ReservationRenewed:
				res.State = domain.ReservationExpired
				if err := e.store.SaveReservation(ctx, res); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
