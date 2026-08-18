package scheduler

import "time"

// TaskID is a unique identifier.
type TaskID string

// TaskState persists task metadata.
type TaskState struct {
	ID         string    `json:"id"`
	Generation int       `json:"generation"`
	Attempts   int       `json:"attempts"`
	NextRun    time.Time `json:"next_run"`
	LastError  string    `json:"last_error,omitempty"`
}
