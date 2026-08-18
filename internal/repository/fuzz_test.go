package repository

import (
	"testing"
)

func FuzzDecodeSnapshotBytes(f *testing.F) {
	f.Add([]byte("LDGR"))
	f.Fuzz(func(t *testing.T, data []byte) {
		DecodeSnapshot(data)
	})
}
