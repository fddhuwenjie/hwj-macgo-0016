package recovery

import (
	"errors"
	"fmt"
	"quota-engine/journal"
)

// VerifyJournal checks journal integrity.
func VerifyJournal(j *journal.Journal) error {
	_, err := j.ReadAll()
	if err != nil {
		return fmt.Errorf("journal verification failed: %w", err)
	}
	return nil
}

// ErrRecoveryFailed indicates recovery failure.
var ErrRecoveryFailed = errors.New("recovery failed")
