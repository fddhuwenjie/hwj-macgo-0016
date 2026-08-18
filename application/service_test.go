package application

import (
	"context"
	"testing"
	"time"

	"quota-engine/domain"
	"quota-engine/internal/clockidcodec"
	"quota-engine/repository"
)

func TestFullChain(t *testing.T) {
	ctx := context.Background()
	clock := clockidcodec.NewFakeClock(time.Now())
	repo := repository.NewMemoryRepository(clock)
	svc := NewService(repo, clock)

	// 1. Create tenant
	tenantID, err := svc.CreateTenant(ctx, "tenant1")
	if err != nil {
		t.Fatal(err)
	}
	// 2. Create pool with limit 100
	poolID, err := svc.CreateQuotaPool(ctx, tenantID, "pool1", 100)
	if err != nil {
		t.Fatal(err)
	}
	// 3. Create reservation 80
	resID, err := svc.CreateReservation(ctx, tenantID, poolID, 80, clock.Now().Add(time.Hour), "res1")
	if err != nil {
		t.Fatal(err)
	}
	// 4. Consume 30
	_, err = svc.Consume(ctx, tenantID, poolID, resID, 30, "cons1")
	if err != nil {
		t.Fatal(err)
	}
	avail, err := svc.AvailableQuota(ctx, tenantID, poolID)
	if err != nil {
		t.Fatal(err)
	}
	if avail != 20 {
		t.Fatalf("expected 20 available during partial consumption, got %d", avail)
	}
	// 5. Settle
	if err := svc.Settle(ctx, tenantID, poolID, resID, domain.SettlementTypeFinal); err != nil {
		t.Fatal(err)
	}
	// 6. Verify available quota
	avail, err = svc.AvailableQuota(ctx, tenantID, poolID)
	if err != nil {
		t.Fatal(err)
	}
	if avail != 70 {
		t.Fatalf("expected 70 available, got %d", avail)
	}
}

func TestConsumeFailureRollback(t *testing.T) {
	ctx := context.Background()
	clock := clockidcodec.NewFakeClock(time.Now())
	repo := repository.NewMemoryRepository(clock)
	svc := NewService(repo, clock)

	tenantID, _ := svc.CreateTenant(ctx, "t")
	poolID, _ := svc.CreateQuotaPool(ctx, tenantID, "p", 100)
	resID, _ := svc.CreateReservation(ctx, tenantID, poolID, 50, clock.Now().Add(time.Hour), "r")

	// consume more than reserved -> should fail
	_, err := svc.Consume(ctx, tenantID, poolID, resID, 100, "fail")
	if err == nil {
		t.Fatal("expected error")
	}
	// Check reservation still active, amount unchanged
	res, err := repo.GetReservation(ctx, resID)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != domain.ReservationActive {
		t.Fatalf("expected active, got %s", res.Status)
	}
	if res.Amount != 50 {
		t.Fatalf("amount changed")
	}
	// Then valid consume should work
	_, err = svc.Consume(ctx, tenantID, poolID, resID, 20, "ok")
	if err != nil {
		t.Fatal(err)
	}
}
