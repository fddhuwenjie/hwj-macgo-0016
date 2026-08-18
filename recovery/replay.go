package recovery

import (
	"encoding/json"
	"quota-engine/journal"
)

// Replay applies journal records to an in-memory state.
func Replay(j *journal.Journal, state interface{}) error {
	records, err := j.ReadAll()
	if err != nil {
		return err
	}
	for _, rec := range records {
		if err := applyRecord(state, rec); err != nil {
			return err
		}
	}
	return nil
}

func applyRecord(state interface{}, data []byte) error {
	// For simplicity, assume state is a map or struct
	return json.Unmarshal(data, state)
}
