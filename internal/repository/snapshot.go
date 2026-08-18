package repository

import (
	"os"
	"path/filepath"
)

// WriteSnapshotAtomic 原子写入快照
func WriteSnapshotAtomic(dir, filename string, data []byte) error {
	tmp := filepath.Join(dir, filename+".tmp")
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, filename))
}
