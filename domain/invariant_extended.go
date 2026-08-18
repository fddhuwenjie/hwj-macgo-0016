package domain

import (
	"fmt"
	"time"
)

// CheckLedgerBalance verifies that for a set of ledger entries, debits equal credits per account.
func CheckLedgerBalance(entries []*LedgerEntry) error {
	balances := make(map[string]int64)
	for _, e := range entries {
		balances[e.DebitAccount] -= e.Amount
		balances[e.CreditAccount] += e.Amount
	}
	for account, balance := range balances {
		if balance != 0 {
			return fmt.Errorf("ledger account %s unbalanced: %d", account, balance)
		}
	}
	return nil
}

// VerifyReservationState checks that reservation fields are consistent with its status.
func VerifyReservationState(r *Reservation) error {
	if r.ID == "" {
		return fmt.Errorf("reservation ID empty")
	}
	if r.TenantID == "" || r.PoolID == "" {
		return fmt.Errorf("reservation tenant/pool empty")
	}
	if r.Amount <= 0 {
		return fmt.Errorf("reservation amount must be positive")
	}
	if r.ExpiresAt.IsZero() {
		return fmt.Errorf("reservation expires_at zero")
	}
	switch r.Status {
	case ReservationPending:
		if r.CreatedAt.IsZero() {
			return fmt.Errorf("pending reservation missing created_at")
		}
	case ReservationActive, ReservationPartiallyConsumed, ReservationRenewed:
		if r.UpdatedAt.Before(r.CreatedAt) {
			return fmt.Errorf("reservation updated before created")
		}
	case ReservationReleased, ReservationExpired, ReservationSettled:
		// terminal states are valid
	default:
		return fmt.Errorf("unknown reservation status %q", r.Status)
	}
	return nil
}

// ValidateQuotaVersionSequence checks that versions for a pool have sequential version numbers.
func ValidateQuotaVersionSequence(versions []*QuotaVersion) error {
	seen := make(map[int]bool)
	for _, v := range versions {
		if v.Version <= 0 {
			return fmt.Errorf("quota version %s has non-positive version %d", v.ID, v.Version)
		}
		if seen[v.Version] {
			return fmt.Errorf("duplicate quota version number %d", v.Version)
		}
		seen[v.Version] = true
	}
	maxVersion := 0
	for _, v := range versions {
		if v.Version > maxVersion {
			maxVersion = v.Version
		}
	}
	for i := 1; i <= maxVersion; i++ {
		if !seen[i] {
			return fmt.Errorf("missing quota version %d", i)
		}
	}
	return nil
}

// EnsureNoNegativeValues checks that amounts in reservation, consumption, ledger are non-negative.
func EnsureNoNegativeValues(reservations []*Reservation, consumptions []*ConsumptionBatch, ledger []*LedgerEntry) error {
	for _, r := range reservations {
		if r.Amount < 0 {
			return fmt.Errorf("reservation %s has negative amount %d", r.ID, r.Amount)
		}
	}
	for _, c := range consumptions {
		if c.Amount < 0 {
			return fmt.Errorf("consumption %s has negative amount %d", c.ID, c.Amount)
		}
	}
	for _, l := range ledger {
		if l.Amount < 0 {
			return fmt.Errorf("ledger entry %s has negative amount %d", l.ID, l.Amount)
		}
	}
	return nil
}

// ComputeLedgerTotals returns total debits and credits from ledger entries.
func ComputeLedgerTotals(entries []*LedgerEntry) (totalDebit, totalCredit int64) {
	for _, e := range entries {
		totalDebit += e.Amount
		totalCredit += e.Amount
	}
	return
}

// IsTerminalReservationStatus returns true if status is terminal.
func IsTerminalReservationStatus(s ReservationStatus) bool {
	switch s {
	case ReservationReleased, ReservationExpired, ReservationSettled:
		return true
	default:
		return false
	}
}

// ValidateExpiryBounds ensures expiry is not before creation and not too far future.
func ValidateExpiryBounds(created, expiry time.Time) error {
	if expiry.Before(created) {
		return fmt.Errorf("expiry before creation")
	}
	if expiry.Sub(created) > 365*24*time.Hour*10 {
		return fmt.Errorf("expiry too far in future")
	}
	return nil
}

// ValidateReservationOwnership checks tenant and pool ownership.
func ValidateReservationOwnership(r *Reservation, tenantID, poolID string) error {
	if r.TenantID != tenantID {
		return fmt.Errorf("reservation tenant mismatch")
	}
	if r.PoolID != poolID {
		return fmt.Errorf("reservation pool mismatch")
	}
	return nil
}

// StateTransitionsFrom returns allowed transitions for a status.
func StateTransitionsFrom(s ReservationStatus) []ReservationStatus {
	return AllowedTransitions[s]
}
