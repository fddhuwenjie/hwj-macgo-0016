package domain

import (
	"fmt"
	"time"
)

// Renewal 表示一次续期操作
type Renewal struct {
	ID           string    `json:"id"`
	ReservationID string   `json:"reservation_id"`
	NewExpiry    time.Time `json:"new_expiry"`
	RequestID    string    `json:"request_id"`
	CreatedAt    time.Time `json:"created_at"`
	Success      bool      `json:"success"`
	FailureReason string   `json:"failure_reason,omitempty"`
}

func NewRenewal(id, reservationID string, newExpiry time.Time, requestID string) *Renewal {
	return &Renewal{
		ID:           id,
		ReservationID: reservationID,
		NewExpiry:    newExpiry,
		RequestID:    requestID,
		CreatedAt:    time.Now().UTC(),
		Success:      true,
	}
}

func (r *Renewal) String() string {
	return fmt.Sprintf("Renewal{ID:%s, ReservationID:%s, NewExpiry:%s, RequestID:%s, Success:%v}", r.ID, r.ReservationID, r.NewExpiry, r.RequestID, r.Success)
}
