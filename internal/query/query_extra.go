package query

import (
	"context"

	"quota-ledger/internal/domain"
)

// GetPoolVersionHistory 返回配额池版本历史
func (s *Service) GetPoolVersionHistory(ctx context.Context, poolID string) ([]*domain.QuotaVersion, error) {
	return s.store.GetAllQuotaVersions(ctx, poolID)
}
