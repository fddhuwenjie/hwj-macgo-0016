package domain

import (
	"fmt"
	"time"
)

// SettlementReceipt 表示结算凭据
type SettlementReceipt struct {
	ID            string    `json:"id"`
	ReservationID string    `json:"reservation_id"`
	Amount        int64     `json:"amount"`
	RequestID     string    `json:"request_id"`
	CreatedAt     time.Time `json:"created_at"`
	Success       bool      `json:"success"`
	FailureReason string    `json:"failure_reason,omitempty"`
}

func NewSettlementReceipt(id, reservationID string, amount int64, requestID string) *SettlementReceipt {
	return &SettlementReceipt{
		ID:            id,
		ReservationID: reservationID,
		Amount:        amount,
		RequestID:     requestID,
		CreatedAt:     time.Now().UTC(),
		Success:       true,
	}
}

func (s *SettlementReceipt) String() string {
	return fmt.Sprintf("SettlementReceipt{ID:%s, ReservationID:%s, Amount:%d, RequestID:%s, Success:%v}", s.ID, s.ReservationID, s.Amount, s.RequestID, s.Success)
}
