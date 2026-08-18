package application

import (
	"context"

	"quota-engine/domain"
	"quota-engine/repository"
)

// BatchAllocateResult holds result of a batch allocation.
type BatchAllocateResult struct {
	PoolID  string
	Success bool
	Error   error
	Amount  int64
}

// BatchAllocate performs multiple allocations, returning per-item results.
func (s *Service) BatchAllocate(ctx context.Context, tenantID string, requests []struct {
	PoolID string
	Amount int64
	Reason string
}) []BatchAllocateResult {
	results := make([]BatchAllocateResult, len(requests))
	for i, req := range requests {
		err := s.withTx(ctx, func(tx repository.Transaction) error {
			pool, err := tx.GetPool(ctx, req.PoolID)
			if err != nil {
				return err
			}
			if pool.TenantID != tenantID {
				return domain.ErrInvalidArgument
			}
			// perform allocation logic similar to Allocate but simplified
			activeVersions, err := tx.GetActiveQuotaVersions(ctx, req.PoolID)
			if err != nil {
				return err
			}
			for _, v := range activeVersions {
				v.Status = domain.QuotaVersionClosed
				v.UpdatedAt = s.clock.Now()
				v.Version++
				if err := tx.UpdateQuotaVersion(ctx, v); err != nil {
					return err
				}
			}
			allVersions, err := tx.GetAllQuotaVersions(ctx, req.PoolID)
			if err != nil {
				return err
			}
			var current int64
			for _, v := range allVersions {
				if v.Status == domain.QuotaVersionActive {
					current += v.Limit
				}
			}
			newLimit := current + req.Amount
			version := domain.NewQuotaVersion(req.PoolID, len(allVersions)+1, newLimit, s.clock.Now(), nil, s.clock)
			if err := tx.CreateQuotaVersion(ctx, version); err != nil {
				return err
			}
			ledger := domain.NewLedgerEntry(tenantID, req.PoolID, "quota_allocated", "unallocated", req.Amount, "batch:"+req.Reason, s.clock)
			if err := tx.AppendLedger(ctx, ledger); err != nil {
				return err
			}
			return tx.AddAuditEvent(ctx, "allocation", tenantID, req.PoolID, "batch_allocated", req.Amount)
		})
		results[i] = BatchAllocateResult{
			PoolID:  req.PoolID,
			Amount:  req.Amount,
			Success: err == nil,
			Error:   err,
		}
	}
	return results
}
