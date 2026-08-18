package domain

import (
	"fmt"
	"sync"
)

// QuotaPool 表示一个配额池，隶属于某个租户
type QuotaPool struct {
	ID       string `json:"id"`
	TenantID string `json:"tenant_id"`
	Name     string `json:"name"`
	mu       sync.RWMutex
}

func NewQuotaPool(id, tenantID, name string) *QuotaPool {
	return &QuotaPool{ID: id, TenantID: tenantID, Name: name}
}

func (p *QuotaPool) GetID() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.ID
}

func (p *QuotaPool) GetTenantID() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.TenantID
}

func (p *QuotaPool) GetName() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Name
}

func (p *QuotaPool) Clone() *QuotaPool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return &QuotaPool{ID: p.ID, TenantID: p.TenantID, Name: p.Name}
}

func (p *QuotaPool) String() string {
	return fmt.Sprintf("QuotaPool{ID:%s, TenantID:%s, Name:%s}", p.ID, p.TenantID, p.Name)
}
