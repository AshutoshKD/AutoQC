package stats

import "testing"

func TestMedianOdd(t *testing.T) {
	got, err := Median([]float64{3, 1, 2})
	if err != nil || got != 2 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestMedianEven(t *testing.T) {
	got, err := Median([]float64{4, 1, 3, 2})
	if err != nil || got != 2.5 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestMedianDoesNotMutate(t *testing.T) {
	in := []float64{3, 1, 2}
	_, _ = Median(in)
	if in[0] != 3 || in[1] != 1 || in[2] != 2 {
		t.Fatalf("input mutated: %v", in)
	}
}
