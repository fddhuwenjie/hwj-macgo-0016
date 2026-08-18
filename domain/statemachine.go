package domain

import "fmt"

// AllowedTransitions defines the valid transitions from a state.
var AllowedTransitions = map[ReservationStatus][]ReservationStatus{
	ReservationPending:           {ReservationActive, ReservationReleased, ReservationExpired},
	ReservationActive:            {ReservationPartiallyConsumed, ReservationReleased, ReservationExpired, ReservationRenewed, ReservationSettled},
	ReservationPartiallyConsumed: {ReservationReleased, ReservationExpired, ReservationSettled, ReservationRenewed},
	ReservationRenewed:           {ReservationPartiallyConsumed, ReservationReleased, ReservationExpired, ReservationSettled},
	ReservationReleased:          {},
	ReservationExpired:           {},
	ReservationSettled:           {},
}

// CanTransition checks if a transition is allowed.
func CanTransition(from, to ReservationStatus) bool {
	targets, ok := AllowedTransitions[from]
	if !ok {
		return false
	}
	for _, t := range targets {
		if t == to {
			return true
		}
	}
	return false
}

// ValidateTransition returns an error if the transition is not allowed.
func ValidateTransition(from, to ReservationStatus) error {
	if !CanTransition(from, to) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidStateTransition, from, to)
	}
	return nil
}
