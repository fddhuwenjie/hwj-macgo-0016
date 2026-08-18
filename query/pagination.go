package query

// Pagination holds page info.
type Pagination struct {
	Offset int
	Limit  int
}

// Paginate applies offset/limit to a slice.
func Paginate[T any](items []T, page Pagination) []T {
	if page.Offset >= len(items) {
		return []T{}
	}
	end := page.Offset + page.Limit
	if end > len(items) {
		end = len(items)
	}
	return items[page.Offset:end]
}
