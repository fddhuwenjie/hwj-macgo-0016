package repository

import (
	"context"
	"errors"
	"sync"

	"quota-ledger/internal/domain"
)

// Store 定义仓库接口
type Store interface {
	SaveTenant(ctx context.Context, t *domain.Tenant) error
	GetTenant(ctx context.Context, id string) (*domain.Tenant, error)
	SavePool(ctx context.Context, p *domain.QuotaPool) error
	GetPool(ctx context.Context, id string) (*domain.QuotaPool, error)
	SaveQuotaVersion(ctx context.Context, v *domain.QuotaVersion) error
	GetQuotaVersion(ctx context.Context, id string) (*domain.QuotaVersion, error)
	GetActiveQuotaVersions(ctx context.Context, poolID string) ([]*domain.QuotaVersion, error)
	SaveAllocation(ctx context.Context, a *domain.Allocation) error
	GetAllocationByRequestID(ctx context.Context, poolID, requestID string) (*domain.Allocation, error)
	SaveReservation(ctx context.Context, r *domain.Reservation) error
	GetReservation(ctx context.Context, id string) (*domain.Reservation, error)
	GetReservationByRequestID(ctx context.Context, poolID, requestID string) (*domain.Reservation, error)
	SaveConsumptionBatch(ctx context.Context, c *domain.ConsumptionBatch) error
	GetConsumptionBatchByRequestID(ctx context.Context, reservationID, requestID string) (*domain.ConsumptionBatch, error)
	ApplyConsumption(ctx context.Context, res *domain.Reservation, batch *domain.ConsumptionBatch, entry *domain.LedgerEntry) error
	SaveRelease(ctx context.Context, r *domain.Release) error
	SaveRenewal(ctx context.Context, r *domain.Renewal) error
	SaveSettlementReceipt(ctx context.Context, s *domain.SettlementReceipt) error
	SaveLedgerEntry(ctx context.Context, e *domain.LedgerEntry) error
	GetLedgerEntries(ctx context.Context, poolID string) ([]*domain.LedgerEntry, error)
	GetAllReservations(ctx context.Context, poolID string) ([]*domain.Reservation, error)
	GetAllAllocations(ctx context.Context, poolID string) ([]*domain.Allocation, error)
	Close() error
}

var ErrStoreClosed = errors.New("store closed")

// BaseStore 提供内存中的快速访问，同时持久化到磁盘
type BaseStore struct {
	mu         sync.RWMutex
	closed     bool
	fileStore  *FileStore
}

func NewBaseStore(fileStore *FileStore) *BaseStore {
	return &BaseStore{fileStore: fileStore}
}

// 实现部分接口，实际 FileStore 会覆盖，这里仅占位
