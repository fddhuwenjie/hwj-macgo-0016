package domain

import (
	"testing"
	"time"

	"quota-engine/internal/clockidcodec"
)

func TestTenantCopy(t *testing.T) {
	clock := clockidcodec.NewFakeClock(time.Now())
	t1 := NewTenant("test", clock)
	t2 := t1.Copy()
	if t1.ID != t2.ID {
		t.Fatal("copy must retain ID")
	}
	t2.Name = "changed"
	if t1.Name == t2.Name {
		t.Fatal("copy must be independent")
	}
}
