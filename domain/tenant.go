package domain

import (
	"time"

	"quota-engine/internal/clockidcodec"
)

// Tenant represents a tenant in the quota ledger.
type Tenant struct {
	ID        string
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int
}

// NewTenant creates a tenant with a new ID and current time.
func NewTenant(name string, clock clockidcodec.Clock) *Tenant {
	now := clock.Now()
	return &Tenant{
		ID:        clockidcodec.NewID("tenant"),
		Name:      name,
		CreatedAt: now,
		UpdatedAt: now,
		Version:   1,
	}
}

// Copy returns a deep copy of the Tenant.
func (t *Tenant) Copy() *Tenant {
	cp := *t
	return &cp
}
