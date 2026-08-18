package application

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"quota-engine/domain"
	"quota-engine/internal/clockidcodec"
	"quota-engine/repository"
)

// ValidationError aggregates multiple validation failures.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: %s: %s", e.Field, e.Message)
}

// NormalizeAmount checks for integer overflow and non-positive values.
func NormalizeAmount(amount int64) (int64, error) {
	if amount <= 0 {
		return 0, domain.ErrInvalidArgument
	}
	if amount > math.MaxInt64/2 {
		return 0, fmt.Errorf("amount too large")
	}
	return amount, nil
}

// CalculateRemainingQuota computes remaining quota with overflow protection.
func CalculateRemainingQuota(allocated, reserved, consumed int64) (int64, error) {
	if reserved < 0 || consumed < 0 || allocated < 0 {
		return 0, domain.ErrInvalidArgument
	}
	totalUsed := reserved + consumed
	if totalUsed < reserved || totalUsed < consumed { // overflow check
		return 0, fmt.Errorf("quota arithmetic overflow")
	}
	remaining := allocated - totalUsed
	if remaining < 0 {
		return 0, domain.ErrInsufficientQuota
	}
	return remaining, nil
}

// CheckReservationOverlap ensures a new reservation doesn't exceed available quota
// considering all active reservations and consumptions.
func CheckReservationOverlap(ctx context.Context, s *Service, tenantID, poolID string, requestedAmount int64) error {
	avail, err := s.AvailableQuota(ctx, tenantID, poolID)
	if err != nil {
		return err
	}
	if requestedAmount > avail {
		return domain.ErrInsufficientQuota
	}
	return nil
}

// AddLedgerEntryWithOverflowCheck creates a ledger entry after validating arithmetic.
func AddLedgerEntryWithOverflowCheck(clock clockidcodec.Clock, tenantID, poolID, debit, credit string, amount int64, reference string) (*domain.LedgerEntry, error) {
	if _, err := NormalizeAmount(amount); err != nil {
		return nil, err
	}
	entry := domain.NewLedgerEntry(tenantID, poolID, debit, credit, amount, reference, clock)
	return entry, nil
}

// ValidateTenantName checks tenant name for basic constraints.
func ValidateTenantName(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("tenant name cannot be empty")
	}
	if len(name) > 256 {
		return fmt.Errorf("tenant name too long")
	}
	if strings.ContainsAny(name, "<>\"'&;") {
		return fmt.Errorf("tenant name contains invalid characters")
	}
	return nil
}

// ValidatePoolName performs similar validation for pool names.
func ValidatePoolName(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("pool name cannot be empty")
	}
	if len(name) > 128 {
		return fmt.Errorf("pool name too long")
	}
	return nil
}

// ValidateReservationExpiry checks expiry time is in the future.
func ValidateReservationExpiry(clock clockidcodec.Clock, expiresAt time.Time) error {
	if expiresAt.Before(clock.Now()) {
		return domain.ErrInvalidArgument
	}
	if expiresAt.Sub(clock.Now()) > 365*24*time.Hour {
		return fmt.Errorf("reservation expiry too far in the future")
	}
	return nil
}

// EnsureNotTerminalState returns an error if reservation is in a terminal state.
func EnsureNotTerminalState(r *domain.Reservation) error {
	switch r.Status {
	case domain.ReservationReleased, domain.ReservationExpired, domain.ReservationSettled:
		return fmt.Errorf("reservation is in terminal state: %s", r.Status)
	default:
		return nil
	}
}

// CheckReservationBelongsToTenantAndPool verifies ownership.
func CheckReservationBelongsToTenantAndPool(r *domain.Reservation, tenantID, poolID string) error {
	if r.TenantID != tenantID {
		return domain.ErrInvalidArgument
	}
	if r.PoolID != poolID {
		return domain.ErrInvalidArgument
	}
	return nil
}

// RetryWithBackoffTemporary is a helper for transient repository errors.
func RetryWithBackoffTemporary(ctx context.Context, maxAttempts int, delay time.Duration, fn func() error) error {
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if err := fn(); err == nil {
			return nil
		} else {
			lastErr = err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay * time.Duration(attempt+1)):
		}
	}
	return lastErr
}

// IsNotFoundError checks if err is domain.ErrNotFound or wraps it.
func IsNotFoundError(err error) bool {
	return errors.Is(err, domain.ErrNotFound)
}

// IsInsufficientQuotaError checks for insufficient quota.
func IsInsufficientQuotaError(err error) bool {
	return errors.Is(err, domain.ErrInsufficientQuota)
}

// SafeAddLedgerToRepository appends a ledger entry with overflow validation.
func SafeAddLedgerToRepository(ctx context.Context, repo repository.Repository, entry *domain.LedgerEntry) error {
	if entry == nil {
		return domain.ErrInvalidArgument
	}
	if entry.Amount <= 0 {
		return domain.ErrInvalidArgument
	}
	return repo.AppendLedger(ctx, entry)
}

// ValidateBatchAllocationRequest validates batch allocation inputs.
func ValidateBatchAllocationRequest(tenantID string, items []AllocationItem) error {
	if tenantID == "" {
		return domain.ErrInvalidArgument
	}
	if len(items) == 0 {
		return domain.ErrInvalidArgument
	}
	for i, item := range items {
		if item.PoolID == "" {
			return &ValidationError{Field: fmt.Sprintf("items[%d].pool_id", i), Message: "pool_id cannot be empty"}
		}
		if item.Amount <= 0 {
			return &ValidationError{Field: fmt.Sprintf("items[%d].amount", i), Message: "amount must be positive"}
		}
	}
	return nil
}

// ApplyGracePeriodToExpiry returns a new expiry time applying grace period if allowed.
func ApplyGracePeriodToExpiry(clock clockidcodec.Clock, currentExpiry time.Time, grace time.Duration) (time.Time, error) {
	if grace < 0 {
		return time.Time{}, domain.ErrInvalidArgument
	}
	newExpiry := currentExpiry.Add(grace)
	if newExpiry.Before(clock.Now()) {
		return time.Time{}, domain.ErrInvalidArgument
	}
	return newExpiry, nil
}
