package clockidcodec

import (
	"testing"
	"time"
)

func TestFakeClock(t *testing.T) {
	base := time.Now()
	fc := NewFakeClock(base)
	if !fc.Now().Equal(base) {
		t.Fatal("initial time mismatch")
	}
	fc.Advance(time.Hour)
	if !fc.Now().Equal(base.Add(time.Hour)) {
		t.Fatal("advance failed")
	}
}
