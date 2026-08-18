package query

import (
	"context"
	"testing"
	"time"

	"quota-engine/domain"
	"quota-engine/internal/clockidcodec"
	"quota-engine/repository"
)

func TestDerivedAvailableQuota(t *testing.T) {
	ctx := context.Background()
	clock := clockidcodec.NewFakeClock(time.Now())
	repo := repository.NewMemoryRepository(clock)
	q := NewDerivedQueries(repo)

	// setup simple data
	tenantID := "t1"
	poolID := "p1"
	pool := domain.NewQuotaPool(tenantID, "pool", clock)
	repo.CreatePool(ctx, pool)
	version := domain.NewQuotaVersion(poolID, 1, 100, clock.Now(), nil, clock)
	repo.CreateQuotaVersion(ctx, version)

	avail, err := q.AvailableQuota(ctx, tenantID, poolID)
	if err != nil {
		t.Fatal(err)
	}
	if avail != 100 {
		t.Fatalf("expected 100, got %d", avail)
	}
}
