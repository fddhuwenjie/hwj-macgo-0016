package recovery

import (
	"os"
	"testing"

	"quota-engine/journal"
)

// FuzzJournalReader tests reading from a journal with arbitrary data.
func FuzzJournalReader(f *testing.F) {
	f.Add([]byte{0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x41})
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff})
	f.Add([]byte{0x00, 0x00, 0x00, 0x00})
	f.Fuzz(func(t *testing.T, data []byte) {
		path := t.TempDir() + "/fuzz.log"
		os.WriteFile(path, data, 0644)
		j, err := journal.Open(path)
		if err != nil {
			return
		}
		defer j.Close()
		_, _ = j.ReadAll()
	})
}
