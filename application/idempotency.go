package application

import (
	"context"

	"quota-engine/domain"
	"quota-engine/repository"
)

// CheckIdempotency checks if an idempotency key already exists.
func (s *Service) CheckIdempotency(ctx context.Context, tenantID, poolID, opHash string) (bool, string, error) {
	key := domain.NewIdempotencyKey(tenantID, poolID, opHash)
	recordID, err := s.repo.GetIdempotencyRecord(ctx, key)
	if err == domain.ErrNotFound {
		return false, "", nil
	}
	if err != nil {
		return false, "", err
	}
	return true, recordID, nil
}

// PutIdempotency stores an idempotency record.
func (s *Service) PutIdempotency(ctx context.Context, tenantID, poolID, opHash, recordID string) error {
	key := domain.NewIdempotencyKey(tenantID, poolID, opHash)
	return s.repo.PutIdempotencyRecord(ctx, key, recordID)
}

// EnsureIdempotencyKey is a helper to use within transaction.
func ensureIdempotencyKey(tx repository.Transaction, ctx context.Context, tenantID, poolID, opHash, recordID string) error {
	key := domain.NewIdempotencyKey(tenantID, poolID, opHash)
	if _, err := tx.GetIdempotencyRecord(ctx, key); err == nil {
		return domain.ErrIdempotencyConflict
	} else if err != domain.ErrNotFound {
		return err
	}
	return tx.PutIdempotencyRecord(ctx, key, recordID)
}
