package repository

import (
	"testing"
)

func TestEncodeDecodeSnapshot(t *testing.T) {
	data := map[string]int{"a": 1, "b": 2}
	encoded, err := EncodeSnapshot(data)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeSnapshot(encoded)
	if err != nil {
		t.Fatal(err)
	}
	m, ok := decoded.(map[string]interface{})
	if !ok {
		t.Fatal("not a map")
	}
	if m["a"] != float64(1) {
		t.Fatalf("unexpected value")
	}
}

func FuzzDecodeSnapshot(f *testing.F) {
	f.Add([]byte("LDGR"))
	f.Fuzz(func(t *testing.T, data []byte) {
		DecodeSnapshot(data)
	})
}
