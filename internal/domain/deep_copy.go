package domain

// 深拷贝辅助
func DeepCopyTenant(t *Tenant) *Tenant {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return &Tenant{ID: t.ID, Name: t.Name}
}
