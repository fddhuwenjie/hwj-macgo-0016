package repository

import (
	"context"

	"quota-engine/domain"
)

// GetConsumptionBatch returns a consumption batch by ID.
func (m *MemoryRepository) GetConsumptionBatch(ctx context.Context, id string) (*domain.ConsumptionBatch, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	batch, ok := m.consumptions[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return batch.Copy(), nil
}

// GetConsumptionBatch returns a consumption batch by ID from file repository.
func (f *FileRepository) GetConsumptionBatch(ctx context.Context, id string) (*domain.ConsumptionBatch, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	batch, ok := f.data.Consumptions[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return batch.Copy(), nil
}
