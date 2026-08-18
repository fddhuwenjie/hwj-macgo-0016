package clockidcodec

import (
	"encoding/json"
	"time"
)

// JSONTime wraps time.Time for consistent JSON encoding.
type JSONTime struct {
	time.Time
}

// MarshalJSON implements json.Marshaler.
func (j JSONTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(j.Time.Format(time.RFC3339Nano))
}

// UnmarshalJSON implements json.Unmarshaler.
func (j *JSONTime) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return err
	}
	j.Time = t
	return nil
}
