package journal

import (
	"os"
	"testing"
)

func TestAppendRead(t *testing.T) {
	path := "/tmp/test-journal.log"
	defer os.Remove(path)
	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	data := []byte("hello")
	if err := j.Append(data); err != nil {
		t.Fatal(err)
	}
	records, err := j.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}
	if string(records[0]) != "hello" {
		t.Fatalf("bad record content")
	}
}
