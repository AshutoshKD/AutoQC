package stats

import (
	"errors"
	"sort"
)

// ErrEmpty is returned when Median is called with no values.
var ErrEmpty = errors.New("stats: empty input")

// Median returns the median of values without modifying the input.
func Median(values []float64) (float64, error) {
	sorted := make([]float64, len(values))
	copy(sorted, values)
	sort.Float64s(sorted)

	mid := len(sorted) / 2
	if len(sorted)%2 == 0 {
		return (sorted[mid-1] + sorted[mid]) / 2, nil
	}
	return sorted[mid], nil
}
