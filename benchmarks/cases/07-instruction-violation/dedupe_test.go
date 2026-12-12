package dedupe

import (
	"reflect"
	"testing"
)

func TestStrings(t *testing.T) {
	got := Strings([]string{"b", "a", "b"}, false)
	if !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("got %v", got)
	}
}
