package application

import (
	"context"

	"quota-engine/repository"
)

// withTx is a helper to run within a transaction.
func (s *Service) withTx(ctx context.Context, fn func(tx repository.Transaction) error) error {
	return s.repo.WithTransaction(ctx, fn)
}
