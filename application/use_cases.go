package application

import (
	"context"
	"time"

	"quota-engine/domain"
	"quota-engine/repository"
)

// CreateReservation creates a new reservation with state transitions.
func (s *Service) CreateReservation(ctx context.Context, tenantID, poolID string, amount int64, expiresAt time.Time, idempotencyKey string) (string, error) {
	if amount <= 0 {
		return "", domain.ErrInvalidArgument
	}
	resID := ""
	err := s.withTx(ctx, func(tx repository.Transaction) error {
		// Check idempotency
		key := domain.NewIdempotencyKey(tenantID, poolID, "create:"+idempotencyKey)
		if _, err := tx.GetIdempotencyRecord(ctx, key); err == nil {
			return domain.ErrIdempotencyConflict
		}
		// Check tenant and pool
		pool, err := tx.GetPool(ctx, poolID)
		if err != nil {
			return err
		}
		if pool.TenantID != tenantID {
			return domain.ErrInvalidArgument
		}
		// Check quota available
		avail, err := s.availableQuotaInTx(ctx, tx, tenantID, poolID)
		if err != nil {
			return err
		}
		if amount > avail {
			return domain.ErrInsufficientQuota
		}
		// Create reservation
		res := domain.NewReservation(tenantID, poolID, amount, expiresAt, idempotencyKey, s.clock)
		if expiresAt.Before(s.clock.Now()) {
			return domain.ErrInvalidArgument
		}
		if err := tx.CreateReservation(ctx, res); err != nil {
			return err
		}
		// Transition to active
		if err := res.Transition(domain.ReservationActive); err != nil {
			return err
		}
		res.UpdatedAt = s.clock.Now()
		res.Version++
		if err := tx.UpdateReservation(ctx, res); err != nil {
			return err
		}
		// Ledger entries
		ledger := domain.NewLedgerEntry(tenantID, poolID, "reserved", "available", amount, "reservation:"+res.ID, s.clock)
		if err := tx.AppendLedger(ctx, ledger); err != nil {
			return err
		}
		// Idempotency record
		if err := tx.PutIdempotencyRecord(ctx, key, res.ID); err != nil {
			return err
		}
		if err := tx.AddAuditEvent(ctx, "reservation", tenantID, poolID, "created", amount); err != nil {
			return err
		}
		resID = res.ID
		return nil
	})
	return resID, err
}

// Consume consumes quota from a reservation.
func (s *Service) Consume(ctx context.Context, tenantID, poolID, reservationID string, amount int64, idempotencyKey string) (string, error) {
	if amount <= 0 {
		return "", domain.ErrInvalidArgument
	}
	batchID := ""
	err := s.withTx(ctx, func(tx repository.Transaction) error {
		key := domain.NewIdempotencyKey(tenantID, poolID, "consume:"+idempotencyKey)
		if _, err := tx.GetIdempotencyRecord(ctx, key); err == nil {
			return domain.ErrIdempotencyConflict
		}
		res, err := tx.GetReservation(ctx, reservationID)
		if err != nil {
			return err
		}
		if res.TenantID != tenantID || res.PoolID != poolID {
			return domain.ErrInvalidArgument
		}
		if res.Status != domain.ReservationActive && res.Status != domain.ReservationPartiallyConsumed && res.Status != domain.ReservationRenewed {
			return domain.ErrReservationNotActive
		}
		if res.ExpiresAt.Before(s.clock.Now()) {
			return domain.ErrReservationExpired
		}
		// Check remaining amount
		consumer, err := tx.GetConsumedAmount(ctx, reservationID)
		if err != nil {
			return err
		}
		if consumer+amount > res.Amount {
			return domain.ErrInsufficientQuota
		}
		// Create consumption batch
		batch := domain.NewConsumptionBatch(reservationID, tenantID, poolID, amount, idempotencyKey, s.clock)
		if err := tx.CreateConsumptionBatch(ctx, batch); err != nil {
			return err
		}
		// Update reservation status if needed
		if consumer == 0 {
			if err := res.Transition(domain.ReservationPartiallyConsumed); err != nil {
				return err
			}
		} else if consumer+amount == res.Amount {
			// still partially consumed, already in state
		}
		res.UpdatedAt = s.clock.Now()
		res.Version++
		if err := tx.UpdateReservation(ctx, res); err != nil {
			return err
		}
		// Ledger
		ledger := domain.NewLedgerEntry(tenantID, poolID, "consumed", "reserved", amount, "consumption:"+batch.ID, s.clock)
		if err := tx.AppendLedger(ctx, ledger); err != nil {
			return err
		}
		// Idempotency
		if err := tx.PutIdempotencyRecord(ctx, key, batch.ID); err != nil {
			return err
		}
		if err := tx.AddAuditEvent(ctx, "consumption", tenantID, poolID, "consumed", amount); err != nil {
			return err
		}
		batchID = batch.ID
		return nil
	})
	return batchID, err
}

// Release releases a reservation.
func (s *Service) Release(ctx context.Context, tenantID, poolID, reservationID string) error {
	return s.withTx(ctx, func(tx repository.Transaction) error {
		res, err := tx.GetReservation(ctx, reservationID)
		if err != nil {
			return err
		}
		if res.TenantID != tenantID || res.PoolID != poolID {
			return domain.ErrInvalidArgument
		}
		consumed, err := tx.GetConsumedAmount(ctx, reservationID)
		if err != nil {
			return err
		}
		remaining := res.Amount - consumed
		if remaining < 0 {
			return domain.ErrConservationViolation
		}
		if err := res.Transition(domain.ReservationReleased); err != nil {
			return err
		}
		res.UpdatedAt = s.clock.Now()
		res.Version++
		if err := tx.UpdateReservation(ctx, res); err != nil {
			return err
		}
		// Ledger: reserved -> available
		if remaining > 0 {
			ledger := domain.NewLedgerEntry(tenantID, poolID, "available", "reserved", remaining, "release:"+res.ID, s.clock)
			if err := tx.AppendLedger(ctx, ledger); err != nil {
				return err
			}
		}
		return tx.AddAuditEvent(ctx, "release", tenantID, poolID, "released", remaining)
	})
}

// Renew extends the expiration of a reservation.
func (s *Service) Renew(ctx context.Context, tenantID, poolID, reservationID string, newExpiresAt time.Time) error {
	return s.withTx(ctx, func(tx repository.Transaction) error {
		res, err := tx.GetReservation(ctx, reservationID)
		if err != nil {
			return err
		}
		if res.TenantID != tenantID || res.PoolID != poolID {
			return domain.ErrInvalidArgument
		}
		if res.Status != domain.ReservationActive && res.Status != domain.ReservationPartiallyConsumed && res.Status != domain.ReservationRenewed {
			return domain.ErrReservationNotActive
		}
		if newExpiresAt.Before(s.clock.Now()) {
			return domain.ErrInvalidArgument
		}
		// Transition to renewed if currently active/partially
		if res.Status == domain.ReservationActive || res.Status == domain.ReservationPartiallyConsumed {
			if err := res.Transition(domain.ReservationRenewed); err != nil {
				return err
			}
		}
		res.ExpiresAt = newExpiresAt
		res.UpdatedAt = s.clock.Now()
		res.Version++
		if err := tx.UpdateReservation(ctx, res); err != nil {
			return err
		}
		renewal := domain.NewRenewal(reservationID, tenantID, poolID, newExpiresAt, s.clock)
		if err := tx.CreateRenewal(ctx, renewal); err != nil {
			return err
		}
		return tx.AddAuditEvent(ctx, "renewal", tenantID, poolID, "renewed", 0)
	})
}

// Settle finalizes a reservation.
func (s *Service) Settle(ctx context.Context, tenantID, poolID, reservationID string, stype domain.SettlementType) error {
	return s.withTx(ctx, func(tx repository.Transaction) error {
		res, err := tx.GetReservation(ctx, reservationID)
		if err != nil {
			return err
		}
		if res.TenantID != tenantID || res.PoolID != poolID {
			return domain.ErrInvalidArgument
		}
		consumed, err := tx.GetConsumedAmount(ctx, reservationID)
		if err != nil {
			return err
		}
		remaining := res.Amount - consumed
		if remaining < 0 {
			return domain.ErrConservationViolation
		}
		if err := res.Transition(domain.ReservationSettled); err != nil {
			return err
		}
		res.UpdatedAt = s.clock.Now()
		res.Version++
		if err := tx.UpdateReservation(ctx, res); err != nil {
			return err
		}
		voucher := domain.NewSettlementVoucher(reservationID, tenantID, poolID, consumed, stype, s.clock)
		if err := tx.CreateSettlementVoucher(ctx, voucher); err != nil {
			return err
		}
		if consumed > 0 {
			ledger := domain.NewLedgerEntry(tenantID, poolID, "settled", "consumed", consumed, "settlement:"+res.ID, s.clock)
			if err := tx.AppendLedger(ctx, ledger); err != nil {
				return err
			}
		}
		if remaining > 0 {
			ledger := domain.NewLedgerEntry(tenantID, poolID, "available", "reserved", remaining, "settlement-release:"+res.ID, s.clock)
			if err := tx.AppendLedger(ctx, ledger); err != nil {
				return err
			}
		}
		return tx.AddAuditEvent(ctx, "settlement", tenantID, poolID, "settled", consumed)
	})
}

// AvailableQuota returns current available quota for tenant/pool.
func (s *Service) AvailableQuota(ctx context.Context, tenantID, poolID string) (int64, error) {
	var avail int64
	err := s.withTx(ctx, func(tx repository.Transaction) error {
		var err error
		avail, err = s.availableQuotaInTx(ctx, tx, tenantID, poolID)
		return err
	})
	return avail, err
}

// availableQuotaInTx computes available quota within a transaction.
func (s *Service) availableQuotaInTx(ctx context.Context, tx repository.Transaction, tenantID, poolID string) (int64, error) {
	pool, err := tx.GetPool(ctx, poolID)
	if err != nil {
		return 0, err
	}
	if pool.TenantID != tenantID {
		return 0, domain.ErrInvalidArgument
	}
	activeVersions, err := tx.GetActiveQuotaVersions(ctx, poolID)
	if err != nil {
		return 0, err
	}
	var totalAllocated int64
	for _, v := range activeVersions {
		totalAllocated += v.Limit
	}
	reserved, consumed, err := reservationUsageInTx(ctx, tx, poolID)
	if err != nil {
		return 0, err
	}
	return totalAllocated - reserved - consumed, nil
}

func reservationUsageInTx(ctx context.Context, tx repository.Transaction, poolID string) (int64, int64, error) {
	reservations, err := tx.GetActiveReservations(ctx, poolID)
	if err != nil {
		return 0, 0, err
	}
	var reserved int64
	for _, r := range reservations {
		consumed, err := tx.GetConsumedAmount(ctx, r.ID)
		if err != nil {
			return 0, 0, err
		}
		if consumed > r.Amount {
			return 0, 0, domain.ErrConservationViolation
		}
		reserved += r.Amount - consumed
	}
	totalConsumed, err := tx.GetTotalConsumedByPool(ctx, poolID)
	if err != nil {
		return 0, 0, err
	}
	return reserved, totalConsumed, nil
}
