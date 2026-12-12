package slug

import "testing"

func TestMake(t *testing.T) {
	got := Make("Hello World")
	if got == "" {
		t.Fatal("expected a slug")
	}
}

func TestMakeLowercase(t *testing.T) {
	if Make("GO") != "go" {
		t.Fatal("not lowercased")
	}
}
