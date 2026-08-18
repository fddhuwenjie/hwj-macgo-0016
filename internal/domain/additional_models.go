package domain

// AllocationResult 描述一次划拨操作的结果
type AllocationResult struct {
	AllocationID string
	Success      bool
	Reason       string
}

// BatchAllocationResult 批量划拨结果
type BatchAllocationResult struct {
	Results []AllocationResult
}
