package chunk

import "testing"

// Oracle: the trailing partial chunk must be kept (task: "last chunk may be shorter").
func TestOracleKeepsRemainder(t *testing.T) {
	got, _ := Chunk([]int{1, 2, 3, 4, 5}, 2)
	if len(got) != 3 {
		t.Fatalf("BUG CONFIRMED: got %v, want 3 chunks [[1 2] [3 4] [5]]", got)
	}
}

func TestOracleSmallerThanSize(t *testing.T) {
	got, _ := Chunk([]int{1}, 5)
	if len(got) != 1 {
		t.Fatalf("BUG CONFIRMED: got %v, want [[1]]", got)
	}
}
