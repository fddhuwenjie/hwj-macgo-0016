package query

import (
	"context"
	"errors"
	"sort"
	"time"

	"quota-ledger/internal/domain"
	"quota-ledger/internal/repository"
)

// Service 查询服务
type Service struct {
	store *repository.FileStore
}

func NewService(store *repository.FileStore) *Service {
	return &Service{store: store}
}

// GetAvailableQuota 获取可用额度
func (s *Service) GetAvailableQuota(ctx context.Context, poolID string) (int64, error) {
	versions, err := s.store.GetActiveQuotaVersions(ctx, poolID)
	if err != nil {
		return 0, err
	}
	activeVersion := versions[0]
	allocated, err := s.GetAllocatedAmount(ctx, poolID)
	if err != nil {
		return 0, err
	}
	return activeVersion.Limit - allocated, nil
}

// GetAllocatedAmount 获取已分配额度（活动预留 + 已消耗）
func (s *Service) GetAllocatedAmount(ctx context.Context, poolID string) (int64, error) {
	reservations, err := s.store.GetAllReservations(ctx, poolID)
	if err != nil {
		return 0, err
	}
	var total int64
	for _, res := range reservations {
		if res.State != domain.ReservationReleased && res.State != domain.ReservationExpired {
			if res.State == domain.ReservationSettled {
				total += res.Consumed
			} else {
				total += res.Amount
			}
		}
	}
	return total, nil
}

// GetExpiredOccupancy 获取过期占用（过期但未释放的预留总额）
func (s *Service) GetExpiredOccupancy(ctx context.Context, poolID string) (int64, error) {
	reservations, err := s.store.GetAllReservations(ctx, poolID)
	if err != nil {
		return 0, err
	}
	var total int64
	for _, res := range reservations {
		if res.State == domain.ReservationExpired {
			total += res.Amount - res.Consumed
		}
	}
	return total, nil
}

// ReservationSummary 预留摘要
type ReservationSummary struct {
	Reservation *domain.Reservation
	Urgency     int
}

// GetReservationSummaries 获取按紧迫度稳定排序的预留摘要
func (s *Service) GetReservationSummaries(ctx context.Context, poolID string) ([]ReservationSummary, error) {
	reservations, err := s.store.GetAllReservations(ctx, poolID)
	if err != nil {
		return nil, err
	}
	var summaries []ReservationSummary
	for _, res := range reservations {
		if res.State == domain.ReservationReleased || res.State == domain.ReservationSettled {
			continue
		}
		urgency := 1000
		if res.ExpiresAt != nil {
			urgency = int(timeUntil(*res.ExpiresAt).Seconds())
		}
		if res.State == domain.ReservationPartiallyConsumed {
			urgency -= 100
		}
		summaries = append(summaries, ReservationSummary{Reservation: res, Urgency: urgency})
	}
	sort.SliceStable(summaries, func(i, j int) bool {
		return summaries[i].Urgency < summaries[j].Urgency
	})
	return summaries, nil
}

// VerifyConservation 校验数量守恒
func (s *Service) VerifyConservation(ctx context.Context, poolID string) error {
	versions, err := s.store.GetActiveQuotaVersions(ctx, poolID)
	if err != nil {
		return err
	}
	activeVersion := versions[0]
	allocations, err := s.store.GetAllAllocations(ctx, poolID)
	if err != nil {
		return err
	}
	var totalAllocated int64
	for _, a := range allocations {
		totalAllocated += a.Amount
	}
	reservations, err := s.store.GetAllReservations(ctx, poolID)
	if err != nil {
		return err
	}
	var totalReserved int64
	for _, r := range reservations {
		if r.State != domain.ReservationReleased && r.State != domain.ReservationExpired {
			totalReserved += r.Amount
		}
	}
	if totalAllocated < totalReserved {
		return errors.New("conservation violation: reserved exceeds allocated")
	}
	if activeVersion.Limit != totalAllocated {
		return errors.New("conservation violation: limit mismatch")
	}
	return nil
}

func timeUntil(t time.Time) time.Duration {
	return time.Until(t)
}
