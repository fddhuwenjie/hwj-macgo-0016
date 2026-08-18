package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// Chain maintains a hash chain of events.
type Chain struct {
	events []Event
}

// NewChain creates an empty chain.
func NewChain() *Chain {
	return &Chain{}
}

// Append adds an event and computes its hash linking to previous.
func (c *Chain) Append(event Event) Event {
	if len(c.events) > 0 {
		event.PrevHash = c.events[len(c.events)-1].Hash
	} else {
		event.PrevHash = ""
	}
	event.Hash = computeHash(event)
	c.events = append(c.events, event)
	return event
}

// Verify checks the integrity of the chain.
func (c *Chain) Verify() error {
	for i, e := range c.events {
		if i == 0 {
			if e.PrevHash != "" {
				return fmt.Errorf("first event prev hash not empty")
			}
		} else {
			if e.PrevHash != c.events[i-1].Hash {
				return fmt.Errorf("chain broken at %d", i)
			}
		}
		if computeHash(e) != e.Hash {
			return fmt.Errorf("hash mismatch at %d", i)
		}
	}
	return nil
}

func computeHash(e Event) string {
	data := fmt.Sprintf("%s|%s|%s|%s|%s|%d|%s", e.ID, e.Timestamp, e.Type, e.TenantID, e.PoolID, e.Amount, e.PrevHash)
	sum := sha256.Sum256([]byte(data))
	return hex.EncodeToString(sum[:])
}
