package domain

// 确保 AdjustmentRecord 有相关方法
func (a *AdjustmentRecord) GetID() string { return a.ID }
func (a *AdjustmentRecord) GetPoolID() string { return a.PoolID }
func (a *AdjustmentRecord) GetAmount() int64 { return a.Amount }
