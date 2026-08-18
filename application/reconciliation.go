package application

import (
	"context"
	"fmt"

	"quota-engine/domain"
	"quota-engine/repository"
)

// ReconciliationResult holds the outcome of a reconciliation check.
type ReconciliationResult struct {
	TenantID       string
	PoolID         string
	Allocated      int64
	Reserved       int64
	Consumed       int64
	Available      int64
	ConservationOK bool
}

// ReconcilePool verifies conservation invariants for a pool.
func (s *Service) ReconcilePool(ctx context.Context, tenantID, poolID string) (*ReconciliationResult, error) {
	var result ReconciliationResult
	err := s.withTx(ctx, func(tx repository.Transaction) error {
		pool, err := tx.GetPool(ctx, poolID)
		if err != nil {
			return err
		}
		if pool.TenantID != tenantID {
			return domain.ErrInvalidArgument
		}
		result.TenantID = tenantID
		result.PoolID = poolID

		versions, err := tx.GetAllQuotaVersions(ctx, poolID)
		if err != nil {
			return err
		}
		for _, v := range versions {
			if v.Status == domain.QuotaVersionActive {
				result.Allocated += v.Limit
			}
		}

		result.Reserved, result.Consumed, err = reservationUsageInTx(ctx, tx, poolID)
		if err != nil {
			return err
		}
		result.Available = result.Allocated - result.Reserved - result.Consumed
		if result.Available < 0 {
			result.ConservationOK = false
		} else {
			result.ConservationOK = true
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// ReconcileAllPools runs reconciliation across all pools of a tenant.
// Since repository lacks a method to list pools for a tenant, we use a helper
// that calls a new method ListPools (added to interface).
func (s *Service) ReconcileAllPools(ctx context.Context, tenantID string) ([]*ReconciliationResult, error) {
	pools, err := s.repo.ListPools(ctx)
	if err != nil {
		return nil, err
	}
	var results []*ReconciliationResult
	for _, pool := range pools {
		if pool.TenantID != tenantID {
			continue
		}
		res, err := s.ReconcilePool(ctx, tenantID, pool.ID)
		if err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, nil
}

// CheckConservationGlobal verifies conservation across all pools.
func (s *Service) CheckConservationGlobal(ctx context.Context) error {
	pools, err := s.repo.ListPools(ctx)
	if err != nil {
		return err
	}
	for _, pool := range pools {
		if _, err := s.ReconcilePool(ctx, pool.TenantID, pool.ID); err != nil {
			return err
		}
	}
	return nil
}

var _ = fmt.Sprintf
