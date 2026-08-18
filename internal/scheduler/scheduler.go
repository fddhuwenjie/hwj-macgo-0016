package scheduler

import (
	"context"
	"time"

	"quota-ledger/internal/audit"
	"quota-ledger/internal/domain"
	"quota-ledger/internal/recovery"
	"quota-ledger/internal/repository"
)

// Scheduler 后台任务调度器
type Scheduler struct {
	store   *repository.FileStore
	recovery *recovery.Manager
	audit   *audit.Logger
}

func NewScheduler(store *repository.FileStore, rec *recovery.Manager, aud *audit.Logger) *Scheduler {
	return &Scheduler{store: store, recovery: rec, audit: aud}
}

// RunOnce 执行一次到期回收
func (s *Scheduler) RunOnce(ctx context.Context) error {
	// 查找过期预留
	reservations, err := s.store.GetAllReservations(ctx, "")
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, res := range reservations {
		if res.ExpiresAt != nil && res.ExpiresAt.Before(now) &&
			(res.State == domain.ReservationActive || res.State == domain.ReservationPartiallyConsumed || res.State == domain.ReservationRenewed) {
			// 标记为过期
			res.State = domain.ReservationExpired
			if err := s.store.SaveReservation(ctx, res); err != nil {
				return err
			}
			s.audit.Log(ctx, "expire_reservation", res.ID, "expired")
		}
	}
	return nil
}

// Start 启动定时任务（这里简化，不实际启动循环）
func (s *Scheduler) Start(ctx context.Context) {
	// 可添加 goroutine，但避免复杂
}
