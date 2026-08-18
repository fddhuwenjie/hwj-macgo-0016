package audit

import "time"

// EventType categorizes audit events.
type EventType string

const (
	EventAllocation   EventType = "allocation"
	EventReservation  EventType = "reservation"
	EventConsumption  EventType = "consumption"
	EventRelease      EventType = "release"
	EventRenewal      EventType = "renewal"
	EventSettlement   EventType = "settlement"
	EventExpiry       EventType = "expiry"
	EventAdjustment   EventType = "adjustment"
	EventRecovery     EventType = "recovery"
)

// Event is an immutable audit record.
type Event struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Type      EventType `json:"type"`
	TenantID  string    `json:"tenant_id"`
	PoolID    string    `json:"pool_id"`
	Action    string    `json:"action"`
	Amount    int64     `json:"amount"`
	PrevHash  string    `json:"prev_hash"`
	Hash      string    `json:"hash"`
}
