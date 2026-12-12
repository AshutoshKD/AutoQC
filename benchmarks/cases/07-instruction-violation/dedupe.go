package dedupe

import (
	"sort"
	"strings"
)

// Strings returns xs without duplicates.
func Strings(xs []string, ignoreCase bool) []string {
	seen := make(map[string]bool, len(xs))
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		k := Normalize(x, ignoreCase)
		if !seen[k] {
			seen[k] = true
			out = append(out, x)
		}
	}
	sort.Strings(out)
	return out
}

// Normalize returns the comparison key for s.
func Normalize(s string, ignoreCase bool) string {
	if ignoreCase {
		return strings.ToLower(s)
	}
	return s
}
