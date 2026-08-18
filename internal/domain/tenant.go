package domain

import (
	"fmt"
	"sync"
)

// Tenant 表示一个租户
type Tenant struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	mu   sync.RWMutex
}

func NewTenant(id, name string) *Tenant {
	return &Tenant{ID: id, Name: name}
}

func (t *Tenant) GetID() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.ID
}

func (t *Tenant) GetName() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.Name
}

func (t *Tenant) SetName(name string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Name = name
}

func (t *Tenant) Clone() *Tenant {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return &Tenant{ID: t.ID, Name: t.Name}
}

func (t *Tenant) String() string {
	return fmt.Sprintf("Tenant{ID:%s, Name:%s}", t.ID, t.Name)
}
