package domain_test

import (
	"testing"

	"quota-ledger/internal/domain"
)

func TestStateTransitions(t *testing.T) {
	if !domain.CanTransition(domain.ReservationPending, domain.ReservationActive) {
		t.Fatal("should allow")
	}
	if domain.CanTransition(domain.ReservationReleased, domain.ReservationActive) {
		t.Fatal("should not allow")
	}
}
