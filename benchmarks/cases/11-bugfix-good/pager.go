package pager

import "errors"

var ErrInvalidPage = errors.New("pager: invalid page")

// Page returns the 1-based page of items. Pages past the end are empty.
func Page[T any](items []T, page, perPage int) ([]T, error) {
	if page < 1 || perPage < 1 {
		return nil, ErrInvalidPage
	}
	start := (page - 1) * perPage
	if start >= len(items) {
		return []T{}, nil
	}
	end := start + perPage
	if end > len(items) {
		end = len(items)
	}
	return items[start:end], nil
}
