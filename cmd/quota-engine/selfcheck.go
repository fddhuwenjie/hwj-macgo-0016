package main

import (
	"context"
	"fmt"
	"time"

	"quota-engine/application"
	"quota-engine/domain"
	"quota-engine/internal/clockidcodec"
	"quota-engine/repository"
)

// runSelfCheck performs a more thorough offline verification.
func runSelfCheck() error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	clock := clockidcodec.NewFakeClock(time.Now())
	repo := repository.NewMemoryRepository(clock)
	svc := application.NewService(repo, clock)

	// 1. Create tenant
	tenantID, err := svc.CreateTenant(ctx, "check-tenant")
	if err != nil {
		return fmt.Errorf("create tenant: %w", err)
	}

	// 2. Create quota pool
	poolID, err := svc.CreateQuotaPool(ctx, tenantID, "check-pool", 100)
	if err != nil {
		return fmt.Errorf("create pool: %w", err)
	}

	// 3. Allocate 100
	if _, err := svc.Allocate(ctx, tenantID, poolID, 100, "initial"); err != nil {
		return fmt.Errorf("allocate: %w", err)
	}

	// 4. Create reservation of 80
	resID, err := svc.CreateReservation(ctx, tenantID, poolID, 80, time.Now().Add(time.Hour), "res-1")
	if err != nil {
		return fmt.Errorf("create reservation: %w", err)
	}

	// 5. Consume 30
	if _, err := svc.Consume(ctx, tenantID, poolID, resID, 30, "consume-1"); err != nil {
		return fmt.Errorf("consume: %w", err)
	}

	// 6. Verify available
	avail, err := svc.AvailableQuota(ctx, tenantID, poolID)
	if err != nil {
		return fmt.Errorf("available quota: %w", err)
	}
	if avail != 20 {
		return fmt.Errorf("expected 20 available, got %d", avail)
	}

	// 7. Settle remaining
	if err := svc.Settle(ctx, tenantID, poolID, resID, domain.SettlementTypeFinal); err != nil {
		return fmt.Errorf("settle: %w", err)
	}

	return nil
}
