package domain

import (
	"fmt"
	"time"
)

// Release 表示一次释放操作
type Release struct {
	ID            string    `json:"id"`
	ReservationID string    `json:"reservation_id"`
	Amount        int64     `json:"amount"`
	RequestID     string    `json:"request_id"`
	CreatedAt     time.Time `json:"created_at"`
	Success       bool      `json:"success"`
	FailureReason string    `json:"failure_reason,omitempty"`
}

func NewRelease(id, reservationID string, amount int64, requestID string) *Release {
	return &Release{
		ID:            id,
		ReservationID: reservationID,
		Amount:        amount,
		RequestID:     requestID,
		CreatedAt:     time.Now().UTC(),
		Success:       true,
	}
}

func (r *Release) String() string {
	return fmt.Sprintf("Release{ID:%s, ReservationID:%s, Amount:%d, RequestID:%s, Success:%v}", r.ID, r.ReservationID, r.Amount, r.RequestID, r.Success)
}
