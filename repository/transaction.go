package repository

import "context"

// TransactionFunc is a function operating within a transaction.
type TransactionFunc func(tx Transaction) error

// Ensure Transaction interface includes all Repository methods.
var _ Transaction = (*memoryTx)(nil)

// contextKey for propagation.
type contextKey string

const txKey contextKey = "tx"

// WithTx stores a transaction in context.
func WithTx(ctx context.Context, tx Transaction) context.Context {
	return context.WithValue(ctx, txKey, tx)
}

// FromContext retrieves transaction from context, nil if absent.
func FromContext(ctx context.Context) Transaction {
	tx, _ := ctx.Value(txKey).(Transaction)
	return tx
}
