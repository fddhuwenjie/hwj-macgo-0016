package repository

import "sync"

// Lockable provides a mutex for implementations.
type Lockable struct {
	mu sync.RWMutex
}

func (l *Lockable) Lock()   { l.mu.Lock() }
func (l *Lockable) Unlock() { l.mu.Unlock() }
func (l *Lockable) RLock()  { l.mu.RLock() }
func (l *Lockable) RUnlock(){ l.mu.RUnlock() }
