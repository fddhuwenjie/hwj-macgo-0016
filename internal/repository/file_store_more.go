package repository

import (
	"context"
	"quota-ledger/internal/domain"
)

// GetAllQuotaVersions 返回指定配额池的所有版本
func (fs *FileStore) GetAllQuotaVersions(ctx context.Context, poolID string) ([]*domain.QuotaVersion, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	var vers []*domain.QuotaVersion
	for _, v := range fs.data.QuotaVersions {
		if v.PoolID == poolID {
			vers = append(vers, v.Clone())
		}
	}
	return vers, nil
}
