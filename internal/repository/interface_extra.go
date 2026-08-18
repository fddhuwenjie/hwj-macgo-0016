package repository

import (
	"context"
	"quota-ledger/internal/domain"
)

// StoreExtra 扩展 Store 接口，包含调整记录方法
type StoreExtra interface {
	SaveAdjustmentRecord(ctx context.Context, a *domain.AdjustmentRecord) error
	GetAdjustmentRecord(ctx context.Context, id string) (*domain.AdjustmentRecord, error)
}
