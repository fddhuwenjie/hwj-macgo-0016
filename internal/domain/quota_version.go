package domain

import (
	"fmt"
	"sync"
)

// QuotaVersion 表示配额池的一个版本，每个版本有独立的上限
type QuotaVersion struct {
	ID      string `json:"id"`
	PoolID  string `json:"pool_id"`
	Version int    `json:"version"`
	Limit   int64  `json:"limit"`
	Active  bool   `json:"active"`
	mu      sync.RWMutex
}

func NewQuotaVersion(id, poolID string, version int, limit int64, active bool) *QuotaVersion {
	return &QuotaVersion{ID: id, PoolID: poolID, Version: version, Limit: limit, Active: active}
}

func (v *QuotaVersion) GetID() string {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.ID
}

func (v *QuotaVersion) GetPoolID() string {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.PoolID
}

func (v *QuotaVersion) GetVersion() int {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.Version
}

func (v *QuotaVersion) GetLimit() int64 {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.Limit
}

func (v *QuotaVersion) IsActive() bool {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.Active
}

func (v *QuotaVersion) SetActive(active bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.Active = active
}

func (v *QuotaVersion) Clone() *QuotaVersion {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return &QuotaVersion{
		ID: v.ID, PoolID: v.PoolID, Version: v.Version,
		Limit: v.Limit, Active: v.Active,
	}
}

func (v *QuotaVersion) String() string {
	return fmt.Sprintf("QuotaVersion{ID:%s, PoolID:%s, Version:%d, Limit:%d, Active:%v}", v.ID, v.PoolID, v.Version, v.Limit, v.Active)
}
