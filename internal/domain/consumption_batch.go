package domain

import (
	"fmt"
	"time"
)

// ConsumptionBatch 表示一次消耗批次
type ConsumptionBatch struct {
	ID            string    `json:"id"`
	ReservationID string    `json:"reservation_id"`
	Amount        int64     `json:"amount"`
	RequestID     string    `json:"request_id"` // 幂等键
	CreatedAt     time.Time `json:"created_at"`
	Success       bool      `json:"success"`
	FailureReason string    `json:"failure_reason,omitempty"`
}

func NewConsumptionBatch(id, reservationID string, amount int64, requestID string) *ConsumptionBatch {
	return &ConsumptionBatch{
		ID:            id,
		ReservationID: reservationID,
		Amount:        amount,
		RequestID:     requestID,
		CreatedAt:     time.Now().UTC(),
		Success:       true,
	}
}

func (c *ConsumptionBatch) String() string {
	return fmt.Sprintf("ConsumptionBatch{ID:%s, ReservationID:%s, Amount:%d, RequestID:%s, Success:%v}", c.ID, c.ReservationID, c.Amount, c.RequestID, c.Success)
}
