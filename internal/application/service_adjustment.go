package application

import (
	"context"
	"quota-ledger/internal/domain"
)

// Adjust 执行调整（增加或减少配额）
func (s *Service) Adjust(ctx context.Context, poolID string, amount int64, reason, requestID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	pool, err := s.repo.GetPool(ctx, poolID)
	if err != nil {
		return err
	}
	versions, err := s.repo.GetActiveQuotaVersions(ctx, poolID)
	if err != nil {
		return err
	}
	activeVersion := versions[0]
	newLimit := activeVersion.Limit + amount
	if newLimit < 0 {
		return domain.ErrInvalidArgument
	}
	// 创建新版本
	newVersion := domain.NewQuotaVersion(generateID("qver"), poolID, activeVersion.Version+1, newLimit, true)
	activeVersion.SetActive(false)

	// 创建调整记录
	adj := domain.NewAdjustmentRecord(generateID("adj"), poolID, amount, reason, requestID)
	// 分录
	entry := domain.NewLedgerEntry(generateID("entry"), poolID, pool.TenantID, amount, newLimit, "adjustment", adj.ID, newVersion.Version)

	if err := s.repo.SaveQuotaVersion(ctx, activeVersion); err != nil {
		return err
	}
	if err := s.repo.SaveQuotaVersion(ctx, newVersion); err != nil {
		return err
	}
	if err := s.repo.SaveAdjustmentRecord(ctx, adj); err != nil {
		return err
	}
	if err := s.repo.SaveLedgerEntry(ctx, entry); err != nil {
		return err
	}
	s.audit.Log(ctx, "adjust", poolID, reason)
	return nil
}
