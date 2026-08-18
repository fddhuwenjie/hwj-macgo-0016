package scheduler

import (
	"context"
	"quota-ledger/internal/domain"
	"quota-ledger/internal/repository"
	"testing"
	"time"
)

func TestBug08BothReapersUsePastCutoff(t *testing.T) {
	ctx := context.Background()
	repo, _ := repository.NewFileStore(t.TempDir(), nil)
	past := time.Now().Add(-time.Hour)
	future := time.Now().Add(time.Hour)
	for _, x := range []struct {
		id  string
		exp time.Time
	}{{"past", past}, {"future", future}} {
		r := domain.NewReservation(x.id, "p", "t", 1, x.id)
		r.State = domain.ReservationActive
		r.ExpiresAt = &x.exp
		_ = repo.SaveReservation(ctx, r)
	}
	_ = (&Scheduler{store: repo, audit: nil}).RunOnce(ctx)
	reaper := &ExpiryReaper{store: repo}
	_ = reaper.ReapExpired(ctx, time.Now())
	p, _ := repo.GetReservation(ctx, "past")
	f, _ := repo.GetReservation(ctx, "future")
	if p.State != domain.ReservationExpired || f.State != domain.ReservationActive {
		t.Fatalf("past=%s future=%s", p.State, f.State)
	}
}
