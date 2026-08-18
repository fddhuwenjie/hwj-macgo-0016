package application

import "time"

type AllocateCommand struct {
	PoolID          string
	Amount          int64
	RequestID       string
	ExpectedVersion int
}

type CreateReservationCommand struct {
	PoolID    string
	Amount    int64
	RequestID string
}

type ConsumeCommand struct {
	ReservationID  string
	Amount         int64
	RequestID      string
	ExpectedVersion int
}

type RenewCommand struct {
	ReservationID  string
	NewExpiry      time.Time
	RequestID      string
	ExpectedVersion int
}

type ReleaseCommand struct {
	ReservationID  string
	RequestID      string
	ExpectedVersion int
}

type SettleCommand struct {
	ReservationID  string
	RequestID      string
	ExpectedVersion int
}
