package audit

import (
	"testing"
	"time"
)

func TestChainVerify(t *testing.T) {
	c := NewChain()
	e1 := Event{ID: "1", Timestamp: time.Now(), Type: EventAllocation, TenantID: "t", PoolID: "p", Amount: 10}
	e1 = c.Append(e1)
	e2 := Event{ID: "2", Timestamp: time.Now(), Type: EventConsumption, TenantID: "t", PoolID: "p", Amount: 5}
	e2 = c.Append(e2)
	if err := c.Verify(); err != nil {
		t.Fatal(err)
	}
	// tamper
	c.events[1].Amount = 100
	if err := c.Verify(); err == nil {
		t.Fatal("expected verification error")
	}
}
