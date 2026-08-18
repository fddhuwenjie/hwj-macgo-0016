package repository

import (
	"context"
	"testing"
	"time"

	"quota-engine/domain"
	"quota-engine/internal/clockidcodec"
)

func TestOptimisticLock(t *testing.T) {
	ctx := context.Background()
	clock := clockidcodec.NewFakeClock(time.Now())
	repo := NewMemoryRepository(clock)

	tenant := domain.NewTenant("t", clock)
	if err := repo.CreateTenant(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	// Simulate concurrent update: fetch twice, modify version, expect conflict
	t1, _ := repo.GetTenant(ctx, tenant.ID)
	t2, _ := repo.GetTenant(ctx, tenant.ID)
	t1.Name = "modified"
	t1.Version++
	if err := repo.UpdateTenant(ctx, t1); err != nil {
		t.Fatal(err)
	}
	t2.Name = "other"
	t2.Version++ // same version as original, now stale
	if err := repo.UpdateTenant(ctx, t2); err != domain.ErrOptimisticLock {
		t.Fatalf("expected optimistic lock error, got %v", err)
	}
}
