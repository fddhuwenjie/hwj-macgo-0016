package domain

// 状态转换表
var allowedTransitions = map[ReservationState][]ReservationState{
	ReservationPending:          {ReservationActive, ReservationReleased, ReservationExpired},
	ReservationActive:           {ReservationPartiallyConsumed, ReservationRenewed, ReservationReleased, ReservationExpired, ReservationSettled},
	ReservationPartiallyConsumed: {ReservationPartiallyConsumed, ReservationRenewed, ReservationReleased, ReservationExpired, ReservationSettled},
	ReservationRenewed:          {ReservationPartiallyConsumed, ReservationRenewed, ReservationReleased, ReservationExpired, ReservationSettled},
	ReservationReleased:         {},
	ReservationExpired:          {},
	ReservationSettled:          {},
}

func CanTransition(from, to ReservationState) bool {
	states, ok := allowedTransitions[from]
	if !ok {
		return false
	}
	for _, s := range states {
		if s == to {
			return true
		}
	}
	return false
}
