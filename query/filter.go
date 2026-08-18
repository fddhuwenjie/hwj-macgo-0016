package query

import (
	"time"

	"quota-engine/domain"
)

// Filter is a predicate on reservations.
type Filter func(res *domain.Reservation) bool

// StatusFilter filters by status.
func StatusFilter(status domain.ReservationStatus) Filter {
	return func(r *domain.Reservation) bool {
		return r.Status == status
	}
}

// PoolFilter filters by pool ID.
func PoolFilter(poolID string) Filter {
	return func(r *domain.Reservation) bool {
		return r.PoolID == poolID
	}
}

// TenantFilter filters by tenant ID.
func TenantFilter(tenantID string) Filter {
	return func(r *domain.Reservation) bool {
		return r.TenantID == tenantID
	}
}

// ExpiringBeforeFilter filters reservations expiring before a time.
func ExpiringBeforeFilter(t time.Time) Filter {
	return func(r *domain.Reservation) bool {
		return r.ExpiresAt.Before(t)
	}
}

// ExpiringAfterFilter filters reservations expiring after a time.
func ExpiringAfterFilter(t time.Time) Filter {
	return func(r *domain.Reservation) bool {
		return r.ExpiresAt.After(t)
	}
}

// ExpiringBetweenFilter filters reservations expiring within a time range.
func ExpiringBetweenFilter(start, end time.Time) Filter {
	return func(r *domain.Reservation) bool {
		return r.ExpiresAt.After(start) && r.ExpiresAt.Before(end)
	}
}

// AmountAboveFilter filters reservations with amount strictly above a threshold.
func AmountAboveFilter(threshold int64) Filter {
	return func(r *domain.Reservation) bool {
		return r.Amount > threshold
	}
}

// AmountBelowFilter filters reservations with amount strictly below a threshold.
func AmountBelowFilter(threshold int64) Filter {
	return func(r *domain.Reservation) bool {
		return r.Amount < threshold
	}
}

// AndFilter combines filters with logical AND.
func AndFilter(filters ...Filter) Filter {
	return func(r *domain.Reservation) bool {
		for _, f := range filters {
			if f == nil {
				continue
			}
			if !f(r) {
				return false
			}
		}
		return true
	}
}

// OrFilter combines filters with logical OR.
func OrFilter(filters ...Filter) Filter {
	return func(r *domain.Reservation) bool {
		for _, f := range filters {
			if f == nil {
				continue
			}
			if f(r) {
				return true
			}
		}
		return false
	}
}

// NotFilter negates a filter.
func NotFilter(f Filter) Filter {
	return func(r *domain.Reservation) bool {
		return !f(r)
	}
}
