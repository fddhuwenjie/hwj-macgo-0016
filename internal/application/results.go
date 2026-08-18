package application

type AllocationResult struct {
	AllocationID string
	Success      bool
	Reason       string
}

type ReservationResult struct {
	ReservationID string
	Success       bool
	Reason        string
}

type ConsumeResult struct {
	BatchID string
	Success bool
	Reason  string
}

type RenewResult struct {
	Success bool
	Reason  string
}

type ReleaseResult struct {
	Success bool
	Reason  string
}

type SettleResult struct {
	ReceiptID string
	Success   bool
	Reason    string
}
