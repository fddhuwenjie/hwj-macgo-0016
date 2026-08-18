package domain

import (
	"time"

	"quota-engine/internal/clockidcodec"
)

// QuotaVersion represents a versioned limit of a quota pool.
type QuotaVersion struct {
	ID        string
	PoolID    string
	Version   int
	Limit     int64
	StartTime time.Time
	EndTime   *time.Time
	Status    QuotaVersionStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

// QuotaVersionStatus is the status of a quota version.
type QuotaVersionStatus string

const (
	QuotaVersionActive QuotaVersionStatus = "active"
	QuotaVersionClosed QuotaVersionStatus = "closed"
)

// NewQuotaVersion creates a new version with given limit.
func NewQuotaVersion(poolID string, version int, limit int64, start time.Time, end *time.Time, clock clockidcodec.Clock) *QuotaVersion {
	now := clock.Now()
	return &QuotaVersion{
		ID:        clockidcodec.NewID("qv"),
		PoolID:    poolID,
		Version:   version,
		Limit:     limit,
		StartTime: start,
		EndTime:   end,
		Status:    QuotaVersionActive,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// IsActive checks if the version is currently active at the given time.
func (v *QuotaVersion) IsActive(now time.Time) bool {
	if v.Status != QuotaVersionActive {
		return false
	}
	if now.Before(v.StartTime) {
		return false
	}
	if v.EndTime != nil && now.After(*v.EndTime) {
		return false
	}
	return true
}

// Copy returns a deep copy.
func (v *QuotaVersion) Copy() *QuotaVersion {
	cp := *v
	if v.EndTime != nil {
		t := *v.EndTime
		cp.EndTime = &t
	}
	return &cp
}
