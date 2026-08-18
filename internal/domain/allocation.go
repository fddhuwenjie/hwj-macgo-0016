package domain

import (
	"fmt"
	"time"
)

// Allocation 表示一次划拨，增加配额池的额度
type Allocation struct {
	ID           string    `json:"id"`
	PoolID       string    `json:"pool_id"`
	Amount       int64     `json:"amount"`
	Version      int       `json:"version"` // 乐观并发版本
	CreatedAt    time.Time `json:"created_at"`
	RequestID    string    `json:"request_id"` // 幂等键
	Success      bool      `json:"success"`
	FailureReason string   `json:"failure_reason,omitempty"`
}

func NewAllocation(id, poolID string, amount int64, version int, requestID string) *Allocation {
	return &Allocation{
		ID:        id,
		PoolID:    poolID,
		Amount:    amount,
		Version:   version,
		CreatedAt: time.Now().UTC(),
		RequestID: requestID,
		Success:   true,
	}
}

func (a *Allocation) String() string {
	return fmt.Sprintf("Allocation{ID:%s, PoolID:%s, Amount:%d, Version:%d, RequestID:%s, Success:%v}", a.ID, a.PoolID, a.Amount, a.Version, a.RequestID, a.Success)
}
