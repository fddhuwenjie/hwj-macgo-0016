package query

import (
	"context"
	"quota-engine/domain"
	"quota-engine/repository"
)

// ReservationQuery provides derived queries.
type ReservationQuery struct {
	repo repository.Repository
}

// NewReservationQuery creates a query service.
func NewReservationQuery(repo repository.Repository) *ReservationQuery {
	return &ReservationQuery{repo: repo}
}

// GetReservationsByPool returns reservations filtered and sorted.
func (q *ReservationQuery) GetReservationsByPool(ctx context.Context, poolID string, filters []Filter, sortUrgency bool) ([]*domain.Reservation, error) {
	all, err := q.repo.GetActiveReservations(ctx, poolID)
	if err != nil {
		return nil, err
	}
	filtered := make([]*domain.Reservation, 0)
	for _, r := range all {
		ok := true
		for _, f := range filters {
			if !f(r) {
				ok = false
				break
			}
		}
		if ok {
			filtered = append(filtered, r)
		}
	}
	if sortUrgency {
		sorter := NewReservationSorter(filtered)
		sorter.SortUrgencyAsc()
		filtered = sorter.Items()
	}
	return filtered, nil
}
