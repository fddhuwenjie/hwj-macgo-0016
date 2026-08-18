package recovery

import (
	"os"
	"testing"

	"quota-engine/journal"
)

func TestVerifyJournal(t *testing.T) {
	path := "/tmp/test-journal-recovery.log"
	defer os.Remove(path)
	j, _ := journal.Open(path)
	defer j.Close()
	j.Append([]byte("data"))
	if err := VerifyJournal(j); err != nil {
		t.Fatal(err)
	}
}
