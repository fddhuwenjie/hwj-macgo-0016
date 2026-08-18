package application

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"quota-ledger/internal/audit"
	"quota-ledger/internal/domain"
	"quota-ledger/internal/journal"
	"quota-ledger/internal/query"
	"quota-ledger/internal/recovery"
	"quota-ledger/internal/repository"
	"quota-ledger/internal/scheduler"
)

// Service 应用服务
type Service struct {
	repo      *repository.FileStore
	journal   *journal.FileJournal
	recovery  *recovery.Manager
	querySvc  *query.Service
	scheduler *scheduler.Scheduler
	audit     *audit.Logger

	mu sync.Mutex
}

func NewService(repo *repository.FileStore, journal *journal.FileJournal, rec *recovery.Manager, qs *query.Service, sch *scheduler.Scheduler, aud *audit.Logger) *Service {
	return &Service{
		repo:      repo,
		journal:   journal,
		recovery:  rec,
		querySvc:  qs,
		scheduler: sch,
		audit:     aud,
	}
}

// CreateTenant 创建租户
func (s *Service) CreateTenant(ctx context.Context, tenant *domain.Tenant) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if tenant == nil || tenant.ID == "" {
		return domain.ErrInvalidArgument
	}
	return s.repo.SaveTenant(ctx, tenant)
}

// CreatePool 创建配额池
func (s *Service) CreatePool(ctx context.Context, pool *domain.QuotaPool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if pool == nil || pool.ID == "" || pool.TenantID == "" {
		return domain.ErrInvalidArgument
	}
	return s.repo.SavePool(ctx, pool)
}

// Allocate 划拨额度
func (s *Service) Allocate(ctx context.Context, cmd AllocateCommand) (*AllocationResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if cmd.Amount <= 0 {
		return nil, domain.ErrInvalidArgument
	}
	// 幂等检查
	if existing, err := s.repo.GetAllocationByRequestID(ctx, cmd.PoolID, cmd.RequestID); err == nil && existing != nil {
		return &AllocationResult{AllocationID: existing.ID, Success: existing.Success, Reason: existing.FailureReason}, nil
	} else if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}
	// 事务：加锁
	s.mu.Lock()
	defer s.mu.Unlock()

	pool, err := s.repo.GetPool(ctx, cmd.PoolID)
	if err != nil {
		return nil, err
	}
	// 获取当前活跃版本
	versions, err := s.repo.GetActiveQuotaVersions(ctx, cmd.PoolID)
	if err != nil {
		return nil, err
	}
	if len(versions) == 0 {
		return nil, domain.ErrNotFound
	}
	activeVersion := versions[0] // 假设只有一个活跃版本，实际应选择最新

	// 乐观并发检查
	if activeVersion.Version != cmd.ExpectedVersion {
		return nil, domain.ErrVersionMismatch
	}

	// 创建账本分录和分配记录
	allocID := generateID("alloc")
	entry := domain.NewLedgerEntry(
		generateID("entry"),
		cmd.PoolID,
		pool.TenantID,
		cmd.Amount,
		activeVersion.Limit+cmd.Amount, // 新的上限？实际上分配增加池的总额度，需要调整版本
		"allocation",
		allocID,
		activeVersion.Version+1,
	)

	// 创建新的配额版本（增加上限）
	newVersion := domain.NewQuotaVersion(
		generateID("qver"),
		cmd.PoolID,
		activeVersion.Version+1,
		activeVersion.Limit+cmd.Amount,
		true,
	)
	// 旧版本设为非活跃
	activeVersion.SetActive(false)

	// 保存所有变更
	if err := s.repo.SaveQuotaVersion(ctx, activeVersion); err != nil {
		return nil, err
	}
	if err := s.repo.SaveQuotaVersion(ctx, newVersion); err != nil {
		return nil, err
	}
	alloc := domain.NewAllocation(allocID, cmd.PoolID, cmd.Amount, newVersion.Version, cmd.RequestID)
	if err := s.repo.SaveAllocation(ctx, alloc); err != nil {
		return nil, err
	}
	if err := s.repo.SaveLedgerEntry(ctx, entry); err != nil {
		return nil, err
	}

	// 审计
	s.audit.Log(ctx, "allocate", cmd.PoolID, fmt.Sprintf("amount=%d", cmd.Amount))
	return &AllocationResult{AllocationID: allocID, Success: true}, nil
}

// CreateReservation 创建预留
func (s *Service) CreateReservation(ctx context.Context, cmd CreateReservationCommand) (*ReservationResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if cmd.Amount <= 0 {
		return nil, domain.ErrInvalidArgument
	}
	// 幂等检查
	if existing, err := s.repo.GetReservationByRequestID(ctx, cmd.PoolID, cmd.RequestID); err == nil && existing != nil {
		return &ReservationResult{ReservationID: existing.ID, Success: true}, nil
	} else if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	pool, err := s.repo.GetPool(ctx, cmd.PoolID)
	if err != nil {
		return nil, err
	}
	versions, err := s.repo.GetActiveQuotaVersions(ctx, cmd.PoolID)
	if err != nil {
		return nil, err
	}
	if len(versions) == 0 {
		return nil, domain.ErrNotFound
	}
	activeVersion := versions[0]

	// 检查可用额度（活动预留+已消耗 <= 上限）
	allocated, err := s.querySvc.GetAllocatedAmount(ctx, cmd.PoolID)
	if err != nil {
		return nil, err
	}
	available := activeVersion.Limit - allocated
	if available < cmd.Amount {
		return nil, domain.ErrInsufficientQuota
	}

	res := domain.NewReservation(generateID("res"), cmd.PoolID, pool.TenantID, cmd.Amount, cmd.RequestID)
	// 初始状态 Pending，需要确认？我们直接激活。
	res.SetState(domain.ReservationActive)
	// 创建分录：预留减少可用额度
	entry := domain.NewLedgerEntry(
		generateID("entry"),
		cmd.PoolID,
		pool.TenantID,
		-cmd.Amount,
		activeVersion.Limit-allocated-cmd.Amount,
		"reservation",
		res.ID,
		activeVersion.Version,
	)

	if err := s.repo.SaveReservation(ctx, res); err != nil {
		return nil, err
	}
	if err := s.repo.SaveLedgerEntry(ctx, entry); err != nil {
		return nil, err
	}
	s.audit.Log(ctx, "create_reservation", res.ID, fmt.Sprintf("amount=%d", cmd.Amount))
	return &ReservationResult{ReservationID: res.ID, Success: true}, nil
}

// Consume 消耗预留
func (s *Service) Consume(ctx context.Context, cmd ConsumeCommand) (*ConsumeResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if cmd.Amount <= 0 {
		return nil, domain.ErrInvalidArgument
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// 幂等检查：作用域为 reservation+request 联合。
	// 必须在乐观并发版本检查之前进行，否则成功的重试会因版本已递增而被误判为冲突；
	// 检查与后续写入同处一把服务锁内，杜绝“检查通过但尚未写入”的并发空窗，
	// 也避免不同预留复用同一 request ID 时被误判为对方的重试。
	if existing, err := s.repo.GetConsumptionBatchByRequestID(ctx, cmd.ReservationID, cmd.RequestID); err == nil && existing != nil {
		return &ConsumeResult{BatchID: existing.ID, Success: existing.Success, Reason: existing.FailureReason}, nil
	} else if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	res, err := s.repo.GetReservation(ctx, cmd.ReservationID)
	if err != nil {
		return nil, err
	}
	if res.State == domain.ReservationReleased || res.State == domain.ReservationExpired || res.State == domain.ReservationSettled {
		return nil, domain.ErrStateInvalid
	}
	available := res.Amount - res.Consumed
	if available < cmd.Amount {
		return nil, domain.ErrInsufficientQuota
	}

	// 乐观并发检查
	if res.Version != cmd.ExpectedVersion {
		return nil, domain.ErrVersionMismatch
	}

	// 更新消耗量和状态
	newConsumed := res.Consumed + cmd.Amount
	res.IncrementConsumed(cmd.Amount)
	if newConsumed == res.Amount {
		res.SetState(domain.ReservationSettled) // 完全消耗，可结算？这里简化，设置 Settled 状态
	} else {
		res.SetState(domain.ReservationPartiallyConsumed)
	}
	res.IncrementVersion()

	// 创建消耗批次
	batch := domain.NewConsumptionBatch(generateID("consume"), res.ID, cmd.Amount, cmd.RequestID)
	// 账本分录：消耗不影响池总额，但记录
	entry := domain.NewLedgerEntry(
		generateID("entry"),
		res.PoolID,
		res.TenantID,
		0, // 消耗不改变池可用，仅记录预留内部变化
		0,
		"consumption",
		batch.ID,
		res.Version,
	)

	// 原子应用：预留更新、消耗批次与账本分录在同一把锁、同一次持久化内写入；
	// 持久化失败时回滚内存变更，使状态、查询视图与磁盘快照保持一致，不留下部分更新。
	if err := s.repo.ApplyConsumption(ctx, res, batch, entry); err != nil {
		return nil, err
	}
	s.audit.Log(ctx, "consume", res.ID, fmt.Sprintf("amount=%d", cmd.Amount))
	return &ConsumeResult{BatchID: batch.ID, Success: true}, nil
}

// Renew 续期预留
func (s *Service) Renew(ctx context.Context, cmd RenewCommand) (*RenewResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	res, err := s.repo.GetReservation(ctx, cmd.ReservationID)
	if err != nil {
		return nil, err
	}
	if res.State == domain.ReservationReleased || res.State == domain.ReservationExpired || res.State == domain.ReservationSettled {
		return nil, domain.ErrStateInvalid
	}
	// 乐观并发
	if res.Version != cmd.ExpectedVersion {
		return nil, domain.ErrVersionMismatch
	}
	res.SetExpiresAt(&cmd.NewExpiry)
	res.SetState(domain.ReservationRenewed)
	res.IncrementVersion()

	// 创建续期记录
	renewal := domain.NewRenewal(generateID("renew"), res.ID, cmd.NewExpiry, cmd.RequestID)
	if err := s.repo.SaveReservation(ctx, res); err != nil {
		return nil, err
	}
	if err := s.repo.SaveRenewal(ctx, renewal); err != nil {
		return nil, err
	}
	s.audit.Log(ctx, "renew", res.ID, fmt.Sprintf("new_expiry=%s", cmd.NewExpiry))
	return &RenewResult{Success: true}, nil
}

// Release 释放预留
func (s *Service) Release(ctx context.Context, cmd ReleaseCommand) (*ReleaseResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	res, err := s.repo.GetReservation(ctx, cmd.ReservationID)
	if err != nil {
		return nil, err
	}
	if res.State == domain.ReservationReleased || res.State == domain.ReservationExpired || res.State == domain.ReservationSettled {
		return nil, domain.ErrStateInvalid
	}
	// 乐观并发
	if res.Version != cmd.ExpectedVersion {
		return nil, domain.ErrVersionMismatch
	}
	// 释放的额度为未消耗部分
	releaseAmount := res.Amount - res.Consumed
	res.SetState(domain.ReservationReleased)
	res.IncrementVersion()

	// 创建释放记录
	release := domain.NewRelease(generateID("rel"), res.ID, releaseAmount, cmd.RequestID)
	// 账本分录：释放增加可用额度
	versions, err := s.repo.GetActiveQuotaVersions(ctx, res.PoolID)
	if err != nil {
		return nil, err
	}
	activeVersion := versions[0]
	entry := domain.NewLedgerEntry(
		generateID("entry"),
		res.PoolID,
		res.TenantID,
		releaseAmount,
		activeVersion.Limit+releaseAmount,
		"release",
		release.ID,
		activeVersion.Version,
	)

	if err := s.repo.SaveReservation(ctx, res); err != nil {
		return nil, err
	}
	if err := s.repo.SaveRelease(ctx, release); err != nil {
		return nil, err
	}
	if err := s.repo.SaveLedgerEntry(ctx, entry); err != nil {
		return nil, err
	}
	s.audit.Log(ctx, "release", res.ID, fmt.Sprintf("amount=%d", releaseAmount))
	return &ReleaseResult{Success: true}, nil
}

// Settle 结算
func (s *Service) Settle(ctx context.Context, cmd SettleCommand) (*SettleResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	res, err := s.repo.GetReservation(ctx, cmd.ReservationID)
	if err != nil {
		return nil, err
	}
	if res.State == domain.ReservationReleased || res.State == domain.ReservationExpired {
		return nil, domain.ErrStateInvalid
	}
	// 乐观并发
	if res.Version != cmd.ExpectedVersion {
		return nil, domain.ErrVersionMismatch
	}
	// 结算金额为已消耗金额
	settleAmount := res.Consumed
	res.SetState(domain.ReservationSettled)
	res.IncrementVersion()

	receipt := domain.NewSettlementReceipt(generateID("settle"), res.ID, settleAmount, cmd.RequestID)
	if err := s.repo.SaveReservation(ctx, res); err != nil {
		return nil, err
	}
	if err := s.repo.SaveSettlementReceipt(ctx, receipt); err != nil {
		return nil, err
	}
	s.audit.Log(ctx, "settle", res.ID, fmt.Sprintf("amount=%d", settleAmount))
	return &SettleResult{ReceiptID: receipt.ID, Success: true}, nil
}

// GetAvailableQuota 获取可用额度
func (s *Service) GetAvailableQuota(ctx context.Context, poolID string) (int64, error) {
	return s.querySvc.GetAvailableQuota(ctx, poolID)
}

// BatchAllocate 批量划拨，支持部分失败
func (s *Service) BatchAllocate(ctx context.Context, cmds []AllocateCommand) ([]AllocationResult, error) {
	results := make([]AllocationResult, len(cmds))
	var firstErr error
	for i, cmd := range cmds {
		res, err := s.Allocate(ctx, cmd)
		if err != nil {
			results[i] = AllocationResult{Success: false, Reason: err.Error()}
			if firstErr == nil {
				firstErr = err
			}
		} else {
			results[i] = *res
		}
	}
	return results, firstErr
}
