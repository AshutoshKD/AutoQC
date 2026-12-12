package fanout

import (
	"context"
	"runtime"
	"testing"
	"time"
)

// Oracle: correct code should pass; check for goroutine leaks after error.
func TestOracleNoLeak(t *testing.T) {
	before := runtime.NumGoroutine()
	for i := 0; i < 20; i++ {
		Map(context.Background(), []string{"a", "b", "c", "d"}, 2, func(ctx context.Context, s string) (int, error) {
			if s == "b" {
				return 0, context.DeadlineExceeded
			}
			return 1, nil
		})
	}
	time.Sleep(50 * time.Millisecond)
	if after := runtime.NumGoroutine(); after > before+1 {
		t.Fatalf("goroutine leak: before %d after %d", before, after)
	}
}
