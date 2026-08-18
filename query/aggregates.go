package query

import (
	"context"
	"time"

	"quota-engine/domain"
)

// PoolUtilization represents utilization metrics for a pool.
type PoolUtilization struct {
	PoolID       string
	Allocated    int64
	Reserved     int64
	Consumed     int64
	Available    int64
	Utilization  float64
	ExpiredCount int
	UrgentCount  int
}

// ComputePoolUtilization computes detailed utilization metrics.
func (d *DerivedQueries) ComputePoolUtilization(ctx context.Context, tenantID, poolID string) (*PoolUtilization, error) {
	util := &PoolUtilization{PoolID: poolID}
	versions, err := d.repo.GetAllQuotaVersions(ctx, poolID)
	if err != nil {
		return nil, err
	}
	for _, v := range versions {
		if v.Status == domain.QuotaVersionActive {
			util.Allocated += v.Limit
		}
	}

	reservations, err := d.repo.GetActiveReservations(ctx, poolID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	for _, r := range reservations {
		if r.Status == domain.ReservationActive || r.Status == domain.ReservationPartiallyConsumed || r.Status == domain.ReservationRenewed {
			consumed, err := d.repo.GetConsumedAmount(ctx, r.ID)
			if err != nil {
				return nil, err
			}
			if consumed > r.Amount {
				return nil, domain.ErrConservationViolation
			}
			util.Reserved += r.Amount - consumed
			if r.ExpiresAt.Before(now) {
				util.ExpiredCount++
			}
			if r.ExpiresAt.Before(now.Add(24 * time.Hour)) {
				util.UrgentCount++
			}
		}
	}

	util.Consumed, err = d.repo.GetTotalConsumedByPool(ctx, poolID)
	if err != nil {
		return nil, err
	}
	util.Available = util.Allocated - util.Reserved - util.Consumed
	if util.Allocated > 0 {
		util.Utilization = float64(util.Reserved+util.Consumed) / float64(util.Allocated)
	}
	return util, nil
}

// GetUrgentReservations returns reservations expiring within a duration.
func (d *DerivedQueries) GetUrgentReservations(ctx context.Context, poolID string, within time.Duration) ([]*domain.Reservation, error) {
	reservations, err := d.repo.GetActiveReservations(ctx, poolID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	var urgent []*domain.Reservation
	for _, r := range reservations {
		if r.ExpiresAt.Sub(now) <= within {
			urgent = append(urgent, r)
		}
	}
	return urgent, nil
}

// GetPoolLedgerEntries returns ledger entries for a pool.
func (d *DerivedQueries) GetPoolLedgerEntries(ctx context.Context, poolID string) ([]*domain.LedgerEntry, error) {
	// Repository does not have a method to list ledger entries by pool; we implement a type assertion.
	if repo, ok := d.repo.(interface {
		GetLedgerByPool(ctx context.Context, poolID string) ([]*domain.LedgerEntry, error)
	}); ok {
		return repo.GetLedgerByPool(ctx, poolID)
	}
	return nil, domain.ErrNotFound
}

// CalculateUtilizationRate returns the utilization rate as a percentage.
func (u *PoolUtilization) CalculateUtilizationRate() float64 {
	if u.Allocated <= 0 {
		return 0
	}
	return u.Utilization * 100
}
