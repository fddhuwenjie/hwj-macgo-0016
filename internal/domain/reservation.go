package domain

import (
	"fmt"
	"sync"
	"time"
)

// ReservationState 预留状态
type ReservationState string

const (
	ReservationPending           ReservationState = "PENDING"
	ReservationActive            ReservationState = "ACTIVE"
	ReservationPartiallyConsumed ReservationState = "PARTIALLY_CONSUMED"
	ReservationRenewed           ReservationState = "RENEWED"
	ReservationReleased          ReservationState = "RELEASED"
	ReservationExpired           ReservationState = "EXPIRED"
	ReservationSettled           ReservationState = "SETTLED"
)

// Reservation 表示一次预留
type Reservation struct {
	ID        string           `json:"id"`
	PoolID    string           `json:"pool_id"`
	TenantID  string           `json:"tenant_id"`
	Amount    int64            `json:"amount"`
	Consumed  int64            `json:"consumed"`
	State     ReservationState `json:"state"`
	Version   int              `json:"version"` // 乐观并发版本
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
	ExpiresAt *time.Time       `json:"expires_at,omitempty"`
	RequestID string           `json:"request_id"` // 幂等键
	mu        sync.RWMutex
}

func NewReservation(id, poolID, tenantID string, amount int64, requestID string) *Reservation {
	now := time.Now().UTC()
	return &Reservation{
		ID:        id,
		PoolID:    poolID,
		TenantID:  tenantID,
		Amount:    amount,
		Consumed:  0,
		State:     ReservationPending,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
		RequestID: requestID,
	}
}

func (r *Reservation) GetID() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.ID
}

func (r *Reservation) GetPoolID() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.PoolID
}

func (r *Reservation) GetTenantID() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.TenantID
}

func (r *Reservation) GetAmount() int64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.Amount
}

func (r *Reservation) GetConsumed() int64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.Consumed
}

func (r *Reservation) GetState() ReservationState {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.State
}

func (r *Reservation) GetVersion() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.Version
}

func (r *Reservation) SetState(state ReservationState) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.State = state
	r.UpdatedAt = time.Now().UTC()
}

func (r *Reservation) IncrementConsumed(amount int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Consumed += amount
	r.UpdatedAt = time.Now().UTC()
}

func (r *Reservation) IncrementVersion() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Version++
	r.UpdatedAt = time.Now().UTC()
}

func (r *Reservation) SetExpiresAt(t *time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ExpiresAt = t
	r.UpdatedAt = time.Now().UTC()
}

func (r *Reservation) Clone() *Reservation {
	r.mu.RLock()
	defer r.mu.RUnlock()
	clone := &Reservation{
		ID: r.ID, PoolID: r.PoolID, TenantID: r.TenantID,
		Amount: r.Amount, Consumed: r.Consumed, State: r.State,
		Version: r.Version, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
		RequestID: r.RequestID,
	}
	if r.ExpiresAt != nil {
		expiresAt := *r.ExpiresAt
		clone.ExpiresAt = &expiresAt
	}
	return clone
}

func (r *Reservation) String() string {
	return fmt.Sprintf("Reservation{ID:%s, PoolID:%s, Amount:%d, Consumed:%d, State:%s, Version:%d}", r.ID, r.PoolID, r.Amount, r.Consumed, r.State, r.Version)
}
