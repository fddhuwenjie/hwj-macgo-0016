package domain

import "fmt"

// TransitionRule represents a rule for validating a transition with additional context.
type TransitionRule struct {
	From ReservationStatus
	To   ReservationStatus
	Condition func(r *Reservation) error
}

// ValidateTransitionWithContext checks transition with extra domain rules.
func ValidateTransitionWithContext(r *Reservation, target ReservationStatus) error {
	if !CanTransition(r.Status, target) {
		return ErrInvalidStateTransition
	}
	// Additional business rules
	switch target {
	case ReservationActive:
		if r.Amount <= 0 {
			return fmt.Errorf("%w: amount must be positive", ErrInvalidArgument)
		}
		if r.ExpiresAt.IsZero() {
			return fmt.Errorf("%w: expiration required", ErrInvalidArgument)
		}
	case ReservationReleased:
		if r.Status == ReservationReleased {
			return ErrInvalidStateTransition
		}
	case ReservationSettled:
		if r.Status == ReservationSettled {
			return ErrInvalidStateTransition
		}
	}
	return nil
}

// TransitionRules returns the list of static rules for documentation.
func TransitionRules() []TransitionRule {
	return []TransitionRule{
		{From: ReservationPending, To: ReservationActive, Condition: nil},
		{From: ReservationActive, To: ReservationPartiallyConsumed, Condition: nil},
		{From: ReservationActive, To: ReservationSettled, Condition: nil},
	}
}
