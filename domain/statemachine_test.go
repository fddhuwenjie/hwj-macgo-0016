package domain

import "testing"

func TestStateMachineTransitions(t *testing.T) {
	tests := []struct {
		from, to ReservationStatus
		want bool
	}{
		{ReservationPending, ReservationActive, true},
		{ReservationActive, ReservationPartiallyConsumed, true},
		{ReservationActive, ReservationSettled, true},
		{ReservationPartiallyConsumed, ReservationRenewed, true},
		{ReservationSettled, ReservationActive, false},
		{ReservationExpired, ReservationActive, false},
	}
	for _, tt := range tests {
		if got := CanTransition(tt.from, tt.to); got != tt.want {
			t.Errorf("CanTransition(%s,%s)=%v, want %v", tt.from, tt.to, got, tt.want)
		}
	}
}
