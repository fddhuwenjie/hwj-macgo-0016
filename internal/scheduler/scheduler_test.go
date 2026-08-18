package scheduler_test

import (
	"context"
	"testing"
	"time"

	"quota-ledger/internal/audit"
	"quota-ledger/internal/domain"
	"quota-ledger/internal/journal"
	"quota-ledger/internal/recovery"
	"quota-ledger/internal/repository"
	"quota-ledger/internal/scheduler"
)

func TestExpiryReaper(t *testing.T) {
	dir := t.TempDir()
	j, _ := journal.NewFileJournal(dir + "/journal")
	store, _ := repository.NewFileStore(dir+"/store", j)
	rec := recovery.NewManager(store, j)
	aud := audit.NewLogger(dir + "/audit.log")
	sch := scheduler.NewScheduler(store, rec, aud)
	ctx := context.Background()

	res := domain.NewReservation("r1", "pool1", "tenant1", 100, "req1")
	exp := time.Now().Add(-time.Hour)
	res.SetExpiresAt(&exp)
	res.State = domain.ReservationActive
	store.SaveReservation(ctx, res)

	if err := sch.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	updated, _ := store.GetReservation(ctx, "r1")
	if updated.State != domain.ReservationExpired {
		t.Fatalf("expected expired, got %s", updated.State)
	}
}
