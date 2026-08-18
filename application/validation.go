package application

import (
	"context"
	"time"

	"quota-engine/domain"
)

// ValidatePoolAccess ensures the tenant owns the pool.
func (s *Service) ValidatePoolAccess(ctx context.Context, tenantID, poolID string) error {
	pool, err := s.repo.GetPool(ctx, poolID)
	if err != nil {
		return err
	}
	if pool.TenantID != tenantID {
		return domain.ErrInvalidArgument
	}
	return nil
}

// ValidateReservationAccess ensures tenant owns the reservation.
func (s *Service) ValidateReservationAccess(ctx context.Context, tenantID, poolID, reservationID string) error {
	res, err := s.repo.GetReservation(ctx, reservationID)
	if err != nil {
		return err
	}
	if res.TenantID != tenantID || res.PoolID != poolID {
		return domain.ErrInvalidArgument
	}
	return nil
}

// EnsurePoolExists checks pool existence.
func (s *Service) EnsurePoolExists(ctx context.Context, poolID string) error {
	_, err := s.repo.GetPool(ctx, poolID)
	return err
}

// EnsureTenantExists checks tenant existence.
func (s *Service) EnsureTenantExists(ctx context.Context, tenantID string) error {
	_, err := s.repo.GetTenant(ctx, tenantID)
	return err
}

// ValidateVersionActive ensures version is active.
func ValidateVersionActive(v *domain.QuotaVersion, now time.Time) error {
	if !v.IsActive(now) {
		return domain.ErrInvalidArgument
	}
	return nil
}
