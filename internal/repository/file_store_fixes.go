package repository

import "quota-ledger/internal/domain"

// 修正 storeData 包含 Adjustments 字段
type storeDataFixed struct {
	// 这里仅用于编译，实际 storeData 已在 file_store.go 定义
	Adjustments map[string]*domain.AdjustmentRecord
}
