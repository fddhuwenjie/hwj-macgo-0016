package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"quota-ledger/internal/application"
	"quota-ledger/internal/audit"
	"quota-ledger/internal/domain"
	"quota-ledger/internal/journal"
	"quota-ledger/internal/query"
	"quota-ledger/internal/recovery"
	"quota-ledger/internal/repository"
	"quota-ledger/internal/scheduler"
)

func main() {
	selfCheck := flag.Bool("self-check", false, "运行自检")
	flag.Parse()

	if *selfCheck {
		if err := runSelfCheck(); err != nil {
			fmt.Fprintf(os.Stderr, "self-check failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("self-check passed")
		os.Exit(0)
	}

	// 默认不运行任何服务，仅打印信息
	fmt.Println("配额预留账本引擎，使用 --self-check 进行自检")
}

func runSelfCheck() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 使用临时目录进行自检
	dir, err := os.MkdirTemp("", "ledger-selfcheck-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	// 初始化各组件
	journal, err := journal.NewFileJournal(dir + "/journal")
	if err != nil {
		return err
	}
	store, err := repository.NewFileStore(dir+"/store", journal)
	if err != nil {
		return err
	}
	recoveryMgr := recovery.NewManager(store, journal)
	auditLogger := audit.NewLogger(dir + "/audit.log")
	queryService := query.NewService(store)
	scheduler := scheduler.NewScheduler(store, recoveryMgr, auditLogger)

	app := application.NewService(store, journal, recoveryMgr, queryService, scheduler, auditLogger)

	// 创建基础数据
	tenant := domain.NewTenant("tenant-1", "测试租户")
	if err := app.CreateTenant(ctx, tenant); err != nil {
		return err
	}
	pool := domain.NewQuotaPool("pool-1", tenant.ID, "测试配额池")
	if err := app.CreatePool(ctx, pool); err != nil {
		return err
	}
	// 配额划拨基于已有的活动版本，从零额度开始建立账本。
	if err := store.SaveQuotaVersion(ctx, domain.NewQuotaVersion("ver-1", pool.ID, 1, 0, true)); err != nil {
		return err
	}
	// 划拨额度
	allocCmd := application.AllocateCommand{
		PoolID:          pool.ID,
		Amount:          1000,
		RequestID:       "alloc-1",
		ExpectedVersion: 1,
	}
	if _, err := app.Allocate(ctx, allocCmd); err != nil {
		return err
	}
	// 创建预留
	resCmd := application.CreateReservationCommand{
		PoolID:    pool.ID,
		Amount:    500,
		RequestID: "res-1",
	}
	reservation, err := app.CreateReservation(ctx, resCmd)
	if err != nil {
		return err
	}
	// 查询可用额度
	avail, err := app.GetAvailableQuota(ctx, pool.ID)
	if err != nil {
		return err
	}
	if avail != 500 {
		return fmt.Errorf("expected 500 available, got %d", avail)
	}
	// 模拟部分消耗
	consumeCmd := application.ConsumeCommand{
		ReservationID:   reservation.ReservationID,
		Amount:          200,
		RequestID:       "consume-1",
		ExpectedVersion: 1,
	}
	if _, err := app.Consume(ctx, consumeCmd); err != nil {
		return err
	}
	// 验证幂等
	if _, err := app.Consume(ctx, consumeCmd); err != nil {
		return fmt.Errorf("idempotent consume failed: %w", err)
	}
	// 启动后台任务（简单触发一次）
	if err := scheduler.RunOnce(ctx); err != nil {
		return err
	}
	// 守恒校验
	if err := queryService.VerifyConservation(ctx, pool.ID); err != nil {
		return err
	}
	return nil
}
