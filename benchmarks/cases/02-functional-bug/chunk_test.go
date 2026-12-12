package chunk

import "testing"

func TestChunkEven(t *testing.T) {
	got, err := Chunk([]int{1, 2, 3, 4}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[1][1] != 4 {
		t.Fatalf("got %v", got)
	}
}

func TestChunkInvalidSize(t *testing.T) {
	if _, err := Chunk([]int{1}, 0); err == nil {
		t.Fatal("want error")
	}
}
