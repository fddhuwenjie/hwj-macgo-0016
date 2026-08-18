package repository

import "context"

// BatchResult holds per-item result.
type BatchResult struct {
	Key     string
	Success bool
	Error   error
}

// RunBatch executes operations, collecting results.
func RunBatch(ctx context.Context, items []string, fn func(ctx context.Context, item string) error) []BatchResult {
	results := make([]BatchResult, len(items))
	for i, item := range items {
		err := fn(ctx, item)
		results[i] = BatchResult{Key: item, Success: err == nil, Error: err}
	}
	return results
}
