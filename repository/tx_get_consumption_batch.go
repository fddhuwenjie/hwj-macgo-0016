package repository

import (
	"context"

	"quota-engine/domain"
)

func (tx *memoryTx) GetConsumptionBatch(ctx context.Context, id string) (*domain.ConsumptionBatch, error) {
	return tx.repo.GetConsumptionBatch(ctx, id)
}

func (tx *fileTx) GetConsumptionBatch(ctx context.Context, id string) (*domain.ConsumptionBatch, error) {
	return tx.repo.GetConsumptionBatch(ctx, id)
}
