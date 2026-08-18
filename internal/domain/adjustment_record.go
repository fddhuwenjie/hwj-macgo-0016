package domain

import (
	"fmt"
	"time"
)

// AdjustmentRecord 表示一次调整记录
type AdjustmentRecord struct {
	ID        string    `json:"id"`
	PoolID    string    `json:"pool_id"`
	Amount    int64     `json:"amount"` // 正数增加，负数减少
	Reason    string    `json:"reason"`
	RequestID string    `json:"request_id"`
	CreatedAt time.Time `json:"created_at"`
	Success   bool      `json:"success"`
	FailureReason string `json:"failure_reason,omitempty"`
}

func NewAdjustmentRecord(id, poolID string, amount int64, reason, requestID string) *AdjustmentRecord {
	return &AdjustmentRecord{
		ID:        id,
		PoolID:    poolID,
		Amount:    amount,
		Reason:    reason,
		RequestID: requestID,
		CreatedAt: time.Now().UTC(),
		Success:   true,
	}
}

func (a *AdjustmentRecord) String() string {
	return fmt.Sprintf("AdjustmentRecord{ID:%s, PoolID:%s, Amount:%d, Reason:%s, RequestID:%s, Success:%v}", a.ID, a.PoolID, a.Amount, a.Reason, a.RequestID, a.Success)
}
