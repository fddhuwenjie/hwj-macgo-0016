package query

import (
	"sort"
	"quota-engine/domain"
)

// ReservationSorter sorts reservations by urgency then ID.
type ReservationSorter struct {
	items []*domain.Reservation
}

// NewReservationSorter creates a sorter.
func NewReservationSorter(items []*domain.Reservation) *ReservationSorter {
	return &ReservationSorter{items: items}
}

// SortUrgencyAsc sorts by expiration time ascending (more urgent first), tie by ID.
func (s *ReservationSorter) SortUrgencyAsc() {
	sort.SliceStable(s.items, func(i, j int) bool {
		if s.items[i].ExpiresAt.Equal(s.items[j].ExpiresAt) {
			return s.items[i].ID < s.items[j].ID
		}
		return s.items[i].ExpiresAt.Before(s.items[j].ExpiresAt)
	})
}

// Items returns the sorted slice.
func (s *ReservationSorter) Items() []*domain.Reservation {
	return s.items
}
