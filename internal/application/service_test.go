package application_test

import (
	"context"
	"testing"

	"quota-ledger/internal/application"
	"quota-ledger/internal/audit"
	"quota-ledger/internal/domain"
	"quota-ledger/internal/journal"
	"quota-ledger/internal/query"
	"quota-ledger/internal/recovery"
	"quota-ledger/internal/repository"
	"quota-ledger/internal/scheduler"
)

func setupService(t *testing.T) (*application.Service, func()) {
	t.Helper()
	dir := t.TempDir()
	j, err := journal.NewFileJournal(dir + "/journal")
	if err != nil {
		t.Fatal(err)
	}
	store, err := repository.NewFileStore(dir+"/store", j)
	if err != nil {
		t.Fatal(err)
	}
	rec := recovery.NewManager(store, j)
	aud := audit.NewLogger(dir + "/audit.log")
	qs := query.NewService(store)
	sch := scheduler.NewScheduler(store, rec, aud)
	svc := application.NewService(store, j, rec, qs, sch, aud)
	cleanup := func() {
		store.Close()
		j.Close()
		aud.Close()
	}
	return svc, cleanup
}

func TestAllocateReserveConsumeReleaseChain(t *testing.T) {
	ctx := context.Background()
	svc, cleanup := setupService(t)
	defer cleanup()

	// 创建租户和池
	tenant := domain.NewTenant("tenant-1", "t")
	if err := svc.CreateTenant(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	pool := domain.NewQuotaPool("pool-1", tenant.ID, "p")
	if err := svc.CreatePool(ctx, pool); err != nil {
		t.Fatal(err)
	}
	// 初始配额版本
	ver := domain.NewQuotaVersion("ver-1", pool.ID, 1, 1000, true)
	if err := svc.GetStoreForTest().SaveQuotaVersion(ctx, ver); err != nil {
		t.Fatal(err)
	}
	res, err := svc.Allocate(ctx, application.AllocateCommand{
		PoolID:          pool.ID,
		Amount:          1000,
		RequestID:       "alloc-1",
		ExpectedVersion: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Success {
		t.Fatal("alloc failed")
	}

	// 创建预留
	res2, err := svc.CreateReservation(ctx, application.CreateReservationCommand{
		PoolID:    pool.ID,
		Amount:    500,
		RequestID: "res-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = res2

	// 消耗部分
	cres, err := svc.Consume(ctx, application.ConsumeCommand{
		ReservationID:   res2.ReservationID,
		Amount:          200,
		RequestID:       "consume-1",
		ExpectedVersion: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = cres

	// 释放
	rres, err := svc.Release(ctx, application.ReleaseCommand{
		ReservationID:   res2.ReservationID,
		RequestID:       "release-1",
		ExpectedVersion: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = rres

	// 验证可用额度
	avail, err := svc.GetAvailableQuota(ctx, pool.ID)
	if err != nil {
		t.Fatal(err)
	}
	if avail != 2000 {
		t.Fatalf("expected 2000, got %d", avail)
	}
}

func TestConcurrentAccess(t *testing.T) {
	ctx := context.Background()
	svc, cleanup := setupService(t)
	defer cleanup()

	tenant := domain.NewTenant("tenant-1", "t")
	svc.CreateTenant(ctx, tenant)
	pool := domain.NewQuotaPool("pool-1", tenant.ID, "p")
	svc.CreatePool(ctx, pool)
	if err := svc.GetStoreForTest().SaveQuotaVersion(ctx, domain.NewQuotaVersion("ver-1", pool.ID, 1, 0, true)); err != nil {
		t.Fatal(err)
	}
	svc.Allocate(ctx, application.AllocateCommand{PoolID: pool.ID, Amount: 1000, RequestID: "alloc-1", ExpectedVersion: 1})

	// 并发创建预留
	const n = 10
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		go func(i int) {
			_, err := svc.CreateReservation(ctx, application.CreateReservationCommand{
				PoolID:    pool.ID,
				Amount:    100,
				RequestID: "res-" + string(rune('a'+i)),
			})
			errs <- err
		}(i)
	}
	for i := 0; i < n; i++ {
		if err := <-errs; err != nil {
			t.Fatalf("concurrent reservation failed: %v", err)
		}
	}
	avail, _ := svc.GetAvailableQuota(ctx, pool.ID)
	if avail != 0 {
		t.Fatalf("expected 0 available after 10*100 reservations, got %d", avail)
	}
}
