package query

import (
	"context"
	"time"

	"quota-engine/domain"
	"quota-engine/repository"
)

// DerivedQueries provides derived metrics.
type DerivedQueries struct {
	repo repository.Repository
}

// NewDerivedQueries creates a derived queries service.
func NewDerivedQueries(repo repository.Repository) *DerivedQueries {
	return &DerivedQueries{repo: repo}
}

// AvailableQuota computes available quota as allocated - reserved - consumed.
func (d *DerivedQueries) AvailableQuota(ctx context.Context, tenantID, poolID string) (int64, error) {
	activeVersions, err := d.repo.GetActiveQuotaVersions(ctx, poolID)
	if err != nil {
		return 0, err
	}
	var allocated int64
	for _, v := range activeVersions {
		allocated += v.Limit
	}
	reserved, consumed, err := d.reservationUsage(ctx, poolID)
	if err != nil {
		return 0, err
	}
	return allocated - reserved - consumed, nil
}

func (d *DerivedQueries) reservationUsage(ctx context.Context, poolID string) (int64, int64, error) {
	reservations, err := d.repo.GetActiveReservations(ctx, poolID)
	if err != nil {
		return 0, 0, err
	}
	var reserved int64
	for _, r := range reservations {
		consumed, err := d.repo.GetConsumedAmount(ctx, r.ID)
		if err != nil {
			return 0, 0, err
		}
		if consumed > r.Amount {
			return 0, 0, domain.ErrConservationViolation
		}
		reserved += r.Amount - consumed
	}
	totalConsumed, err := d.repo.GetTotalConsumedByPool(ctx, poolID)
	if err != nil {
		return 0, 0, err
	}
	return reserved, totalConsumed, nil
}

// ExpiredOccupancy returns total amount of expired but not released reservations.
func (d *DerivedQueries) ExpiredOccupancy(ctx context.Context, poolID string) (int64, error) {
	reservations, err := d.repo.GetActiveReservations(ctx, poolID)
	if err != nil {
		return 0, err
	}
	var total int64
	now := time.Now() // ideally injected clock
	for _, r := range reservations {
		if r.ExpiresAt.Before(now) {
			total += r.Amount
		}
	}
	return total, nil
}

// ReservationCounts returns counts of reservations by status for a pool.
func (d *DerivedQueries) ReservationCounts(ctx context.Context, poolID string) (map[domain.ReservationStatus]int, error) {
	reservations, err := d.repo.GetActiveReservations(ctx, poolID)
	if err != nil {
		return nil, err
	}
	counts := make(map[domain.ReservationStatus]int)
	for _, r := range reservations {
		counts[r.Status]++
	}
	return counts, nil
}

// TotalConsumedByReservation returns total consumed amount for a reservation.
func (d *DerivedQueries) TotalConsumedByReservation(ctx context.Context, reservationID string) (int64, error) {
	return d.repo.GetConsumedAmount(ctx, reservationID)
}

var _ = domain.ErrNotFound
