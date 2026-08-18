package recovery

import (
	"os"
	"path/filepath"
	"time"
)

// RotateSnapshots keeps a number of recent snapshots.
func RotateSnapshots(dir string, keep int) error {
	files, err := filepath.Glob(filepath.Join(dir, "snapshot-*.json"))
	if err != nil {
		return err
	}
	if len(files) <= keep {
		return nil
	}
	// sort by modification time
	type fileTime struct {
		path string
		t    time.Time
	}
	var fts []fileTime
	for _, f := range files {
		info, err := os.Stat(f)
		if err != nil {
			continue
		}
		fts = append(fts, fileTime{f, info.ModTime()})
	}
	// simple selection sort to delete oldest
	for i := 0; i < len(fts)-keep; i++ {
		oldest := 0
		for j := 1; j < len(fts); j++ {
			if fts[j].t.Before(fts[oldest].t) {
				oldest = j
			}
		}
		os.Remove(fts[oldest].path)
		fts = append(fts[:oldest], fts[oldest+1:]...)
	}
	return nil
}
