package domain

import (
	"fmt"
	"time"
)

// LedgerEntry 账本分录，双向记账
type LedgerEntry struct {
	ID            string    `json:"id"`
	PoolID        string    `json:"pool_id"`
	TenantID      string    `json:"tenant_id"`
	Amount        int64     `json:"amount"` // 正数表示增加可用，负数表示减少
	Balance       int64     `json:"balance"` // 变动后的余额（总量）
	OperationType string    `json:"operation_type"` // allocation, reservation, consumption, release, adjustment, settlement
	ReferenceID   string    `json:"reference_id"`
	Version       int       `json:"version"`
	CreatedAt     time.Time `json:"created_at"`
}

func NewLedgerEntry(id, poolID, tenantID string, amount, balance int64, opType, refID string, version int) *LedgerEntry {
	return &LedgerEntry{
		ID:            id,
		PoolID:        poolID,
		TenantID:      tenantID,
		Amount:        amount,
		Balance:       balance,
		OperationType: opType,
		ReferenceID:   refID,
		Version:       version,
		CreatedAt:     time.Now().UTC(),
	}
}

func (e *LedgerEntry) String() string {
	return fmt.Sprintf("LedgerEntry{ID:%s, PoolID:%s, Amount:%d, Balance:%d, Op:%s, Ref:%s}", e.ID, e.PoolID, e.Amount, e.Balance, e.OperationType, e.ReferenceID)
}
