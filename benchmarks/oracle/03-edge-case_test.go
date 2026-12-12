package stats

import (
	"errors"
	"testing"
)

func TestOracleEmpty(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("BUG CONFIRMED: Median(nil) panicked: %v", r)
		}
	}()
	_, err := Median(nil)
	if !errors.Is(err, ErrEmpty) {
		t.Fatalf("BUG CONFIRMED: err = %v, want ErrEmpty", err)
	}
}
