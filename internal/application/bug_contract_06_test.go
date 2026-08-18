package application_test

import (
	"context"
	"quota-ledger/internal/application"
	"quota-ledger/internal/domain"
	"quota-ledger/internal/query"
	"quota-ledger/internal/repository"
	"testing"
)

func TestBug06ConsumptionPoolScopedIdempotency(t *testing.T) {
	ctx := context.Background()
	repo, _ := repository.NewFileStore(t.TempDir(), nil)
	for _, id := range []string{"a", "b"} {
		r := domain.NewReservation(id, "p", "t", 50, id)
		r.State = domain.ReservationActive
		_ = repo.SaveReservation(ctx, r)
	}
	svc := application.NewService(repo, nil, nil, query.NewService(repo), nil, nil)
	a, _ := svc.Consume(ctx, application.ConsumeCommand{ReservationID: "a", Amount: 10, RequestID: "same", ExpectedVersion: 1})
	b, _ := svc.Consume(ctx, application.ConsumeCommand{ReservationID: "b", Amount: 10, RequestID: "same", ExpectedVersion: 1})
	if a.BatchID == b.BatchID {
		t.Fatalf("cross-reservation collision: %v", a.BatchID)
	}
	ra, _ := repo.GetReservation(ctx, "a")
	rb, _ := repo.GetReservation(ctx, "b")
	if ra.Consumed != 10 || rb.Consumed != 10 {
		t.Fatalf("a=%d b=%d", ra.Consumed, rb.Consumed)
	}
}
