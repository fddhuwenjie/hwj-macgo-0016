package recovery

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// SnapshotWriter writes atomic snapshots.
type SnapshotWriter struct {
	dir string
}

// NewSnapshotWriter creates a writer.
func NewSnapshotWriter(dir string) *SnapshotWriter {
	return &SnapshotWriter{dir: dir}
}

// Write writes a snapshot atomically using temp file + rename.
func (w *SnapshotWriter) Write(data interface{}) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	tmp := filepath.Join(w.dir, "snapshot.tmp")
	if err := os.WriteFile(tmp, b, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(w.dir, "snapshot.json"))
}

// Load reads the current snapshot.
func LoadSnapshot(dir string, v interface{}) error {
	b, err := os.ReadFile(filepath.Join(dir, "snapshot.json"))
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}
