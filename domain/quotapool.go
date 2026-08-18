package domain

import (
	"time"

	"quota-engine/internal/clockidcodec"
)

// QuotaPool represents a quota pool owned by a tenant.
type QuotaPool struct {
	ID        string
	TenantID  string
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int
}

// NewQuotaPool creates a new quota pool.
func NewQuotaPool(tenantID, name string, clock clockidcodec.Clock) *QuotaPool {
	now := clock.Now()
	return &QuotaPool{
		ID:        clockidcodec.NewID("pool"),
		TenantID:  tenantID,
		Name:      name,
		CreatedAt: now,
		UpdatedAt: now,
		Version:   1,
	}
}

// Copy returns a deep copy.
func (p *QuotaPool) Copy() *QuotaPool {
	cp := *p
	return &cp
}
