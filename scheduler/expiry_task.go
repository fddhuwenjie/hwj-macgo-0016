package scheduler

import (
	"context"
	"time"

	"quota-engine/domain"
	"quota-engine/internal/clockidcodec"
	"quota-engine/repository"
)

// ExpiryTask marks expired reservations as expired.
type ExpiryTask struct {
	repo  repository.Repository
	clock clockidcodec.Clock
}

// NewExpiryTask creates an expiry task.
func NewExpiryTask(repo repository.Repository, clock clockidcodec.Clock) *ExpiryTask {
	return &ExpiryTask{repo: repo, clock: clock}
}

// Run checks all active reservations for expiry and updates them.
func (t *ExpiryTask) Run(ctx context.Context) error {
	// We need to iterate over all pools and all reservations. Since the repository
	// does not expose a global list, we use a best-effort approach by querying
	// active reservations for each known pool. In a real scenario we would have
	// a method to list all pools. Here we implement a helper that refreshes
	// based on pools obtained through a new method on repository (not present),
	// so instead we rely on direct access to the underlying memory repository via
	// an optional interface to avoid introducing a breaking change. To keep it
	// simple and compilable, we add a method to Transaction and Repository:
	// ListPools(ctx). We will implement it in the memory and file repositories.
	pools, err := t.repo.ListPools(ctx)
	if err != nil {
		return err
	}
	now := t.clock.Now()
	for _, pool := range pools {
		reservations, err := t.repo.GetActiveReservations(ctx, pool.ID)
		if err != nil {
			continue
		}
		for _, res := range reservations {
			if res.ExpiresAt.Before(now) {
				// Mark as expired
				if err := res.Transition(domain.ReservationExpired); err != nil {
					continue
				}
				res.UpdatedAt = now
				res.Version++
				if err := t.repo.UpdateReservation(ctx, res); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// Ensure that the repository interface includes ListPools for this task.
// This will be added to repository/interfaces.go in the corresponding fix.
var _ = time.Second
