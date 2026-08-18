package application

import (
	"context"

	"quota-engine/domain"
	"quota-engine/internal/clockidcodec"
	"quota-engine/repository"
)

// Service orchestrates use cases.
type Service struct {
	repo  repository.Repository
	clock clockidcodec.Clock
}

// NewService creates a new application service.
func NewService(repo repository.Repository, clock clockidcodec.Clock) *Service {
	return &Service{repo: repo, clock: clock}
}

// CreateTenant creates a new tenant.
func (s *Service) CreateTenant(ctx context.Context, name string) (string, error) {
	tenant := domain.NewTenant(name, s.clock)
	if err := s.repo.CreateTenant(ctx, tenant); err != nil {
		return "", err
	}
	return tenant.ID, nil
}

// CreateQuotaPool creates a new pool for tenant.
func (s *Service) CreateQuotaPool(ctx context.Context, tenantID, name string, initialLimit int64) (string, error) {
	if _, err := s.repo.GetTenant(ctx, tenantID); err != nil {
		return "", err
	}
	pool := domain.NewQuotaPool(tenantID, name, s.clock)
	if err := s.repo.CreatePool(ctx, pool); err != nil {
		return "", err
	}
	// Create initial version
	version := domain.NewQuotaVersion(pool.ID, 1, initialLimit, s.clock.Now(), nil, s.clock)
	if err := s.repo.CreateQuotaVersion(ctx, version); err != nil {
		return "", err
	}
	return pool.ID, nil
}

// Allocate adds additional quota to a pool by creating a new version.
func (s *Service) Allocate(ctx context.Context, tenantID, poolID string, amount int64, reason string) (string, error) {
	if amount <= 0 {
		return "", domain.ErrInvalidArgument
	}
	var newVersionID string
	err := s.repo.WithTransaction(ctx, func(tx repository.Transaction) error {
		pool, err := tx.GetPool(ctx, poolID)
		if err != nil {
			return err
		}
		if pool.TenantID != tenantID {
			return domain.ErrInvalidArgument
		}
		// Close current active version
		activeVersions, err := tx.GetActiveQuotaVersions(ctx, poolID)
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
		// New version with existing active limits + amount
		var currentAllocated int64
		allVersions, err := tx.GetAllQuotaVersions(ctx, poolID)
		if err != nil {
			return err
		}
		for _, v := range allVersions {
			if v.Status == domain.QuotaVersionActive {
				currentAllocated += v.Limit
			}
		}
		newLimit := currentAllocated + amount
		newVersion := domain.NewQuotaVersion(poolID, len(allVersions)+1, newLimit, s.clock.Now(), nil, s.clock)
		newVersionID = newVersion.ID
		if err := tx.CreateQuotaVersion(ctx, newVersion); err != nil {
			return err
		}
		// Ledger entries
		ledger := domain.NewLedgerEntry(tenantID, poolID, "quota_allocated", "unallocated", amount, "allocate:"+reason, s.clock)
		if err := tx.AppendLedger(ctx, ledger); err != nil {
			return err
		}
		return tx.AddAuditEvent(ctx, "allocation", tenantID, poolID, "allocated", amount)
	})
	return newVersionID, err
}
