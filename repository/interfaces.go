package repository

import (
	"context"

	"quota-engine/domain"
)

// Repository is the main storage interface.
type Repository interface {
	CreateTenant(ctx context.Context, tenant *domain.Tenant) error
	GetTenant(ctx context.Context, id string) (*domain.Tenant, error)

	CreatePool(ctx context.Context, pool *domain.QuotaPool) error
	GetPool(ctx context.Context, id string) (*domain.QuotaPool, error)
	ListPools(ctx context.Context) ([]*domain.QuotaPool, error)

	CreateQuotaVersion(ctx context.Context, version *domain.QuotaVersion) error
	UpdateQuotaVersion(ctx context.Context, version *domain.QuotaVersion) error
	GetActiveQuotaVersions(ctx context.Context, poolID string) ([]*domain.QuotaVersion, error)
	GetAllQuotaVersions(ctx context.Context, poolID string) ([]*domain.QuotaVersion, error)

	CreateReservation(ctx context.Context, reservation *domain.Reservation) error
	UpdateReservation(ctx context.Context, reservation *domain.Reservation) error
	GetReservation(ctx context.Context, id string) (*domain.Reservation, error)
	GetActiveReservations(ctx context.Context, poolID string) ([]*domain.Reservation, error)

	CreateConsumptionBatch(ctx context.Context, batch *domain.ConsumptionBatch) error
	GetConsumptionBatch(ctx context.Context, id string) (*domain.ConsumptionBatch, error)
	GetConsumedAmount(ctx context.Context, reservationID string) (int64, error)
	GetTotalConsumedByPool(ctx context.Context, poolID string) (int64, error)

	CreateRelease(ctx context.Context, release *domain.Release) error
	CreateRenewal(ctx context.Context, renewal *domain.Renewal) error
	CreateSettlementVoucher(ctx context.Context, voucher *domain.SettlementVoucher) error

	AppendLedger(ctx context.Context, entry *domain.LedgerEntry) error

	GetIdempotencyRecord(ctx context.Context, key domain.IdempotencyKey) (string, error)
	PutIdempotencyRecord(ctx context.Context, key domain.IdempotencyKey, recordID string) error

	AddAuditEvent(ctx context.Context, eventType, tenantID, poolID, action string, amount int64) error

	WithTransaction(ctx context.Context, fn func(tx Transaction) error) error
}

// Transaction represents a transactional context.
type Transaction interface {
	Repository
}
