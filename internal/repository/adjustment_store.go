package repository

import (
	"context"
	"quota-ledger/internal/domain"
)

// SaveAdjustmentRecord 保存调整记录（当前实现为简化，不持久化）
func (fs *FileStore) SaveAdjustmentRecord(ctx context.Context, a *domain.AdjustmentRecord) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return nil
}

// GetAdjustmentRecord 获取调整记录（当前实现总返回未找到）
func (fs *FileStore) GetAdjustmentRecord(ctx context.Context, id string) (*domain.AdjustmentRecord, error) {
	return nil, domain.ErrNotFound
}
