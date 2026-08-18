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

// TestBug06ConsumeAtomicPersistenceAndReplay 验证消耗的原子持久化与重启后幂等重放：
//   - 两个不同预留复用同一 request ID 不会互相误判重试；
//   - 消耗的 Consumed/State 经一次持久化全部落盘，重启后与内存一致；
//   - 重启后幂等索引由主数据重建，重放返回原批次且不重复计入，也不影响另一预留。
func TestBug06ConsumeAtomicPersistenceAndReplay(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	repo, err := repository.NewFileStore(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"a", "b"} {
		r := domain.NewReservation(id, "p", "t", 50, id)
		r.State = domain.ReservationActive
		if err := repo.SaveReservation(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	svc := application.NewService(repo, nil, nil, query.NewService(repo), nil, nil)
	a, err := svc.Consume(ctx, application.ConsumeCommand{ReservationID: "a", Amount: 10, RequestID: "same", ExpectedVersion: 1})
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.Consume(ctx, application.ConsumeCommand{ReservationID: "b", Amount: 10, RequestID: "same", ExpectedVersion: 1})
	if err != nil {
		t.Fatal(err)
	}
	if a.BatchID == b.BatchID {
		t.Fatalf("cross-reservation collision: %v", a.BatchID)
	}

	// 重启仓库：从磁盘快照重建，幂等索引由主数据派生重建
	repo.Close()
	repo2, err := repository.NewFileStore(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer repo2.Close()
	svc2 := application.NewService(repo2, nil, nil, query.NewService(repo2), nil, nil)

	// 持久化数据一致：两个预留的 Consumed 与 State 均已落盘
	ra, _ := repo2.GetReservation(ctx, "a")
	rb, _ := repo2.GetReservation(ctx, "b")
	if ra.Consumed != 10 || rb.Consumed != 10 {
		t.Fatalf("after restart a=%d b=%d", ra.Consumed, rb.Consumed)
	}
	if ra.State != domain.ReservationPartiallyConsumed || rb.State != domain.ReservationPartiallyConsumed {
		t.Fatalf("state not persisted: a=%s b=%s", ra.State, rb.State)
	}

	// 重启后幂等重放仍按 reservation+request 隔离：重放 a 返回原批次且不重复计入
	replayA, err := svc2.Consume(ctx, application.ConsumeCommand{ReservationID: "a", Amount: 10, RequestID: "same", ExpectedVersion: 1})
	if err != nil {
		t.Fatal(err)
	}
	if replayA.BatchID != a.BatchID {
		t.Fatalf("replay a should return same batch %v, got %v", a.BatchID, replayA.BatchID)
	}
	ra2, _ := repo2.GetReservation(ctx, "a")
	if ra2.Consumed != 10 {
		t.Fatalf("replay must not double-count: a=%d", ra2.Consumed)
	}

	// 重放 a 不应影响 b 的幂等记录：b 仍可独立重放，返回自身批次
	replayB, err := svc2.Consume(ctx, application.ConsumeCommand{ReservationID: "b", Amount: 10, RequestID: "same", ExpectedVersion: 1})
	if err != nil {
		t.Fatal(err)
	}
	if replayB.BatchID != b.BatchID {
		t.Fatalf("replay b should return same batch %v, got %v", b.BatchID, replayB.BatchID)
	}
}
