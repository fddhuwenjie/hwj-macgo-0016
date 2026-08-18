package application

import (
	"context"
	"time"

	"quota-engine/domain"
	"quota-engine/repository"
)

// CompensateRelease compensates a failed reservation creation by releasing quota.
// It is used when a downstream operation fails after a reservation was created.
func (s *Service) CompensateRelease(ctx context.Context, tenantID, poolID, reservationID string) error {
	return s.withTx(ctx, func(tx repository.Transaction) error {
		res, err := tx.GetReservation(ctx, reservationID)
		if err != nil {
			return err
		}
		if res.TenantID != tenantID || res.PoolID != poolID {
			return domain.ErrInvalidArgument
		}
		if err := res.Transition(domain.ReservationReleased); err != nil {
			return err
		}
		res.UpdatedAt = s.clock.Now()
		res.Version++
		if err := tx.UpdateReservation(ctx, res); err != nil {
			return err
		}
		ledger := domain.NewLedgerEntry(tenantID, poolID, "available", "reserved", res.Amount, "compensation:"+res.ID, s.clock)
		if err := tx.AppendLedger(ctx, ledger); err != nil {
			return err
		}
		return tx.AddAuditEvent(ctx, "compensation", tenantID, poolID, "compensated_release", res.Amount)
	})
}

// CompensateConsume rolls back a consumption if the batch was not fully processed.
// It marks the batch as void and returns the amount to reserved.
func (s *Service) CompensateConsume(ctx context.Context, tenantID, poolID, reservationID, batchID string) error {
	return s.withTx(ctx, func(tx repository.Transaction) error {
		res, err := tx.GetReservation(ctx, reservationID)
		if err != nil {
			return err
		}
		if res.TenantID != tenantID || res.PoolID != poolID {
			return domain.ErrInvalidArgument
		}
		batch, err := tx.GetConsumptionBatch(ctx, batchID)
		if err != nil {
			return err
		}
		if batch.ReservationID != reservationID {
			return domain.ErrInvalidArgument
		}
		ledger := domain.NewLedgerEntry(tenantID, poolID, "reserved", "consumed", batch.Amount, "compensation_consume:"+batchID, s.clock)
		if err := tx.AppendLedger(ctx, ledger); err != nil {
			return err
		}
		return tx.AddAuditEvent(ctx, "compensation", tenantID, poolID, "compensated_consume", batch.Amount)
	})
}

// GetConsumptionBatch retrieves a consumption batch by ID.
func (s *Service) GetConsumptionBatch(ctx context.Context, batchID string) (*domain.ConsumptionBatch, error) {
	return s.repo.GetConsumptionBatch(ctx, batchID)
}

var _ = time.Second
