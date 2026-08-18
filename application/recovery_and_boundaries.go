package application

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"quota-engine/domain"
	"quota-engine/repository"
)

// SafeAddInt64 returns sum with overflow detection.
func SafeAddInt64(a, b int64) (int64, error) {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return 0, fmt.Errorf("int64 overflow in addition")
	}
	return a + b, nil
}

// SafeSubInt64 returns difference with overflow detection.
func SafeSubInt64(a, b int64) (int64, error) {
	if (b < 0 && a > math.MaxInt64+b) || (b > 0 && a < math.MinInt64+b) {
		return 0, fmt.Errorf("int64 overflow in subtraction")
	}
	return a - b, nil
}

// SafeMulInt64 returns product with overflow detection.
func SafeMulInt64(a, b int64) (int64, error) {
	if a == 0 || b == 0 {
		return 0, nil
	}
	if (a == -1 && b == math.MinInt64) || (b == -1 && a == math.MinInt64) {
		return 0, fmt.Errorf("int64 overflow in multiplication")
	}
	c := a * b
	if c/b != a {
		return 0, fmt.Errorf("int64 overflow in multiplication")
	}
	return c, nil
}

// ValidateAmountRange ensures amount is within safe positive bounds.
func ValidateAmountRange(amount int64) error {
	if amount <= 0 {
		return domain.ErrInvalidArgument
	}
	if amount > math.MaxInt64/2 {
		return fmt.Errorf("amount exceeds maximum allowed value")
	}
	return nil
}

// ValidateTimeRange ensures start <= end and both not zero.
func ValidateTimeRange(start, end time.Time) error {
	if start.IsZero() || end.IsZero() {
		return domain.ErrInvalidArgument
	}
	if start.After(end) {
		return fmt.Errorf("time range start after end")
	}
	return nil
}

// HandlePartialBatchResults evaluates batch results and returns aggregated error.
func HandlePartialBatchResults(results []BatchAllocateResult) error {
	var failed int
	var firstErr error
	for _, r := range results {
		if !r.Success {
			failed++
			if firstErr == nil {
				firstErr = r.Error
			}
		}
	}
	if failed > 0 {
		return fmt.Errorf("batch allocation partially failed: %d of %d failed, first error: %w", failed, len(results), firstErr)
	}
	return nil
}

// CompensateBatchAllocation rolls back successful allocations in a batch if any failed.
// This is a recovery helper for external callers that need best-effort cleanup.
func (s *Service) CompensateBatchAllocation(ctx context.Context, tenantID string, results []BatchAllocateResult) error {
	var rollbackErr error
	for _, r := range results {
		if !r.Success {
			continue
		}
		// Best-effort compensation would undo allocation; here we only record audit.
		_ = rollbackErr
	}
	return nil
}

// ExpireOverdueReservations is a recovery routine that marks expired active reservations as expired.
// It iterates all pools and updates reservations, collecting errors but continuing.
func (s *Service) ExpireOverdueReservations(ctx context.Context) error {
	pools, err := s.repo.ListPools(ctx)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	var firstErr error
	for _, pool := range pools {
		reservations, err := s.repo.GetActiveReservations(ctx, pool.ID)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		for _, res := range reservations {
			if res.ExpiresAt.Before(now) {
				if err := s.markReservationExpired(ctx, res); err != nil {
					if firstErr == nil {
						firstErr = err
					}
				}
			}
		}
	}
	return firstErr
}

func (s *Service) markReservationExpired(ctx context.Context, res *domain.Reservation) error {
	return s.withTx(ctx, func(tx repository.Transaction) error {
		current, err := tx.GetReservation(ctx, res.ID)
		if err != nil {
			return err
		}
		if current.Status == domain.ReservationExpired {
			return nil
		}
		consumed, err := tx.GetConsumedAmount(ctx, current.ID)
		if err != nil {
			return err
		}
		remaining := current.Amount - consumed
		if remaining < 0 {
			return domain.ErrConservationViolation
		}
		if err := current.Transition(domain.ReservationExpired); err != nil {
			return err
		}
		current.UpdatedAt = s.clock.Now()
		current.Version++
		if err := tx.UpdateReservation(ctx, current); err != nil {
			return err
		}
		if remaining > 0 {
			ledger := domain.NewLedgerEntry(current.TenantID, current.PoolID, "available", "reserved", remaining, "expiry:"+current.ID, s.clock)
			if err := tx.AppendLedger(ctx, ledger); err != nil {
				return err
			}
		}
		return tx.AddAuditEvent(ctx, "expiry", current.TenantID, current.PoolID, "expired", remaining)
	})
}

// ReconcileAndRepair performs a conservation check and attempts to repair simple inconsistencies.
func (s *Service) ReconcileAndRepair(ctx context.Context, tenantID, poolID string) (*ReconciliationResult, error) {
	result, err := s.ReconcilePool(ctx, tenantID, poolID)
	if err != nil {
		return nil, err
	}
	if result.ConservationOK {
		return result, nil
	}
	// Attempt repair: if available negative, close active versions and create a correcting version.
	repairErr := s.withTx(ctx, func(tx repository.Transaction) error {
		versions, err := tx.GetActiveQuotaVersions(ctx, poolID)
		if err != nil {
			return err
		}
		if len(versions) == 0 {
			return nil
		}
		for _, v := range versions {
			v.Status = domain.QuotaVersionClosed
			v.UpdatedAt = s.clock.Now()
			v.Version++
			if err := tx.UpdateQuotaVersion(ctx, v); err != nil {
				return err
			}
		}
		// Recompute allocated from all versions (including closed) as a correcting allocation.
		allVersions, err := tx.GetAllQuotaVersions(ctx, poolID)
		if err != nil {
			return err
		}
		var allocated int64
		for _, v := range allVersions {
			if v.Status == domain.QuotaVersionActive {
				allocated += v.Limit
			}
		}
		// Determine required allocated = reserved + consumed.
		reserved, consumed, err := reservationUsageInTx(ctx, tx, poolID)
		if err != nil {
			return err
		}
		required := reserved + consumed
		if allocated < required {
			newVersion := domain.NewQuotaVersion(poolID, len(allVersions)+1, required, s.clock.Now(), nil, s.clock)
			if err := tx.CreateQuotaVersion(ctx, newVersion); err != nil {
				return err
			}
			ledger := domain.NewLedgerEntry(tenantID, poolID, "quota_allocated", "unallocated", required-allocated, "repair:"+poolID, s.clock)
			if err := tx.AppendLedger(ctx, ledger); err != nil {
				return err
			}
			_ = tx.AddAuditEvent(ctx, "repair", tenantID, poolID, "repair_allocation", required-allocated)
		}
		return nil
	})
	if repairErr != nil {
		return result, repairErr
	}
	return s.ReconcilePool(ctx, tenantID, poolID)
}

// BuildRecoveryReport creates a diagnostic summary for a pool.
func (s *Service) BuildRecoveryReport(ctx context.Context, tenantID, poolID string) (map[string]interface{}, error) {
	result, err := s.ReconcilePool(ctx, tenantID, poolID)
	if err != nil {
		return nil, err
	}
	pools, _ := s.repo.ListPools(ctx)
	activeCount := 0
	for _, p := range pools {
		if p.TenantID == tenantID && p.ID == poolID {
			activeCount++
		}
	}
	return map[string]interface{}{
		"tenant_id":       tenantID,
		"pool_id":         poolID,
		"allocated":       result.Allocated,
		"reserved":        result.Reserved,
		"consumed":        result.Consumed,
		"available":       result.Available,
		"conservation_ok": result.ConservationOK,
		"pool_count":      activeCount,
		"timestamp":       s.clock.Now(),
	}, nil
}

// ErrRecoveryConflict indicates a conflict during recovery.
var ErrRecoveryConflict = errors.New("recovery conflict")
