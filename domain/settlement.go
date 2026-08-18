package domain

import (
	"time"

	"quota-engine/internal/clockidcodec"
)

// SettlementVoucher represents the final settlement of a reservation.
type SettlementVoucher struct {
	ID            string
	ReservationID string
	TenantID      string
	PoolID        string
	Amount        int64
	Type          SettlementType
	SettledAt     time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Version       int
}

// SettlementType indicates whether settlement is final or partial.
type SettlementType string

const (
	SettlementTypeFinal   SettlementType = "final"
	SettlementTypePartial SettlementType = "partial"
)

// NewSettlementVoucher creates a settlement voucher.
func NewSettlementVoucher(reservationID, tenantID, poolID string, amount int64, stype SettlementType, clock clockidcodec.Clock) *SettlementVoucher {
	now := clock.Now()
	return &SettlementVoucher{
		ID:            clockidcodec.NewID("settle"),
		ReservationID: reservationID,
		TenantID:      tenantID,
		PoolID:        poolID,
		Amount:        amount,
		Type:          stype,
		SettledAt:     now,
		CreatedAt:     now,
		UpdatedAt:     now,
		Version:       1,
	}
}

// Copy returns a deep copy.
func (s *SettlementVoucher) Copy() *SettlementVoucher {
	cp := *s
	return &cp
}
