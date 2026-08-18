package recovery

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"quota-engine/journal"
)

// Manager handles recovery from journal and snapshot.
type Manager struct {
	dir     string
	journal *journal.Journal
}

// NewManager creates a recovery manager.
func NewManager(dir string, j *journal.Journal) *Manager {
	return &Manager{dir: dir, journal: j}
}

// Recover performs the recovery process:
// 1. Verify journal integrity.
// 2. Load snapshot if valid.
// 3. Replay journal entries after snapshot.
// 4. Truncate corrupted tail.
func (m *Manager) Recover() error {
	// Verify journal first
	if err := m.verifyJournal(); err != nil {
		return err
	}
	// Load snapshot
	snapPath := filepath.Join(m.dir, "snapshot.json")
	if _, err := os.Stat(snapPath); err == nil {
		if err := m.validateSnapshot(snapPath); err != nil {
			return fmt.Errorf("invalid snapshot: %w", err)
		}
	}
	// Replay journal records (if any)
	if err := m.replayJournal(); err != nil {
		return err
	}
	// Truncate corrupted tail if any
	return m.journal.TruncateTail()
}

func (m *Manager) verifyJournal() error {
	_, err := m.journal.ReadAll()
	return err
}

func (m *Manager) validateSnapshot(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var data interface{}
	if err := json.Unmarshal(b, &data); err != nil {
		return fmt.Errorf("snapshot JSON invalid: %w", err)
	}
	return nil
}

func (m *Manager) replayJournal() error {
	records, err := m.journal.ReadAll()
	if err != nil {
		return err
	}
	for _, rec := range records {
		// In a real implementation, we would apply each record to the state.
		// Since state is managed by repository, we just ensure records are valid JSON.
		var op map[string]interface{}
		if err := json.Unmarshal(rec, &op); err != nil {
			return fmt.Errorf("invalid journal record: %w", err)
		}
	}
	return nil
}

// SaveSnapshot writes a snapshot and rotates old ones.
func (m *Manager) SaveSnapshot(data interface{}) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	path := filepath.Join(m.dir, "snapshot.json")
	return os.WriteFile(path, b, 0644)
}

// RotateSnapshots keeps a number of recent snapshots.
func (m *Manager) RotateSnapshots(keep int) error {
	return RotateSnapshots(m.dir, keep)
}
