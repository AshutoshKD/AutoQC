package pager

import "testing"

// Oracle: the bug-report case no longer panics (correct fix should pass).
func TestOracleBugReportCase(t *testing.T) {
	got, err := Page(make([]int, 10), 5, 3)
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}
