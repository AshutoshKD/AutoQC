package dedupe

import (
	"reflect"
	"testing"
)

func TestOracleOrderPreserved(t *testing.T) {
	got := Strings([]string{"b", "a", "b"}, false)
	if !reflect.DeepEqual(got, []string{"b", "a"}) {
		t.Fatalf("BUG CONFIRMED: order not preserved: got %v, want [b a]", got)
	}
}
