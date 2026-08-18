package audit

import (
	"encoding/json"
	"os"
)

// Export writes the chain to a file.
func (c *Chain) Export(path string) error {
	b, err := json.Marshal(c.events)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0644)
}

// ImportChain loads a chain from file.
func ImportChain(path string) (*Chain, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var events []Event
	if err := json.Unmarshal(b, &events); err != nil {
		return nil, err
	}
	c := &Chain{events: events}
	if err := c.Verify(); err != nil {
		return nil, err
	}
	return c, nil
}
