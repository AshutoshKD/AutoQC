package slug

import "testing"

func TestOracleCollapsesRuns(t *testing.T) {
	for in, want := range map[string]string{"Hello,  World!": "hello-world", "a -- b": "a-b"} {
		if got := Make(in); got != want {
			t.Errorf("BUG CONFIRMED: Make(%q) = %q, want %q", in, got, want)
		}
	}
}
