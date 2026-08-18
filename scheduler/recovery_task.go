package scheduler

import (
	"context"
	"time"

	"quota-engine/repository"
	"quota-engine/recovery"
)

// RecoveryTask periodically verifies journal integrity and triggers snapshot rotation.
type RecoveryTask struct {
	repo      repository.Repository
	recovery  *recovery.Manager
	keepCount int
}

// NewRecoveryTask creates a recovery task.
func NewRecoveryTask(repo repository.Repository, rec *recovery.Manager, keep int) *RecoveryTask {
	return &RecoveryTask{
		repo:      repo,
		recovery:  rec,
		keepCount: keep,
	}
}

// Run performs recovery checks and rotates snapshots if needed.
func (t *RecoveryTask) Run(ctx context.Context) error {
	if t.recovery == nil {
		return nil
	}
	// Verify journal integrity
	if err := t.recovery.Recover(); err != nil {
		return err
	}
	// Rotate snapshots
	if t.keepCount > 0 {
		return t.recovery.RotateSnapshots(t.keepCount)
	}
	return nil
}

// SnapshotTask periodically saves a snapshot of the repository.
type SnapshotTask struct {
	repo      repository.Repository
	recovery  *recovery.Manager
	interval  time.Duration
}

// NewSnapshotTask creates a snapshot task.
func NewSnapshotTask(repo repository.Repository, rec *recovery.Manager, interval time.Duration) *SnapshotTask {
	return &SnapshotTask{
		repo:     repo,
		recovery: rec,
		interval: interval,
	}
}

// Run saves a snapshot.
func (t *SnapshotTask) Run(ctx context.Context) error {
	if t.recovery == nil {
		return nil
	}
	// In a real implementation, we would serialize the repository state.
	// Here we just call a dummy save.
	return t.recovery.SaveSnapshot(nil)
}
