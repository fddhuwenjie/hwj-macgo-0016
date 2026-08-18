package query_test

import (
	"context"
	"testing"
	"time"

	"quota-ledger/internal/domain"
	"quota-ledger/internal/journal"
	"quota-ledger/internal/query"
	"quota-ledger/internal/repository"
)

func TestStableSortByUrgency(t *testing.T) {
	dir := t.TempDir()
	j, _ := journal.NewFileJournal(dir + "/journal")
	store, _ := repository.NewFileStore(dir+"/store", j)
	qs := query.NewService(store)
	ctx := context.Background()

	// 创建两个预留，过期时间不同
	now := time.Now()
	res1 := domain.NewReservation("r1", "pool1", "tenant1", 100, "req1")
	res1.SetExpiresAt(timePtr(now.Add(1 * time.Hour)))
	res1.State = domain.ReservationActive
	store.SaveReservation(ctx, res1)

	res2 := domain.NewReservation("r2", "pool1", "tenant1", 200, "req2")
	res2.SetExpiresAt(timePtr(now.Add(30 * time.Minute)))
	res2.State = domain.ReservationActive
	store.SaveReservation(ctx, res2)

	summaries, err := qs.GetReservationSummaries(ctx, "pool1")
	if err != nil {
		t.Fatal(err)
	}
	if len(summaries) != 2 {
		t.Fatalf("expected 2 summaries, got %d", len(summaries))
	}
	// r2 更紧迫，应排前面
	if summaries[0].Reservation.ID != "r2" {
		t.Fatalf("expected r2 first, got %s", summaries[0].Reservation.ID)
	}
}

func timePtr(t time.Time) *time.Time { return &t }
