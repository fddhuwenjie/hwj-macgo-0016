package domain

import (
	"time"

	"quota-engine/internal/clockidcodec"
)

// LedgerEntry represents a double-entry accounting entry.
type LedgerEntry struct {
	ID            string
	TenantID      string
	PoolID        string
	DebitAccount  string
	CreditAccount string
	Amount        int64
	Reference     string
	CreatedAt     time.Time
	Version       int
}

// NewLedgerEntry creates a new ledger entry.
func NewLedgerEntry(tenantID, poolID, debit, credit string, amount int64, reference string, clock clockidcodec.Clock) *LedgerEntry {
	return &LedgerEntry{
		ID:            clockidcodec.NewID("ledger"),
		TenantID:      tenantID,
		PoolID:        poolID,
		DebitAccount:  debit,
		CreditAccount: credit,
		Amount:        amount,
		Reference:     reference,
		CreatedAt:     clock.Now(),
		Version:       1,
	}
}

// Copy returns a deep copy.
func (l *LedgerEntry) Copy() *LedgerEntry {
	cp := *l
	return &cp
}
