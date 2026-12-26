package sets

import (
	"slices"
	"testing"
)

// TestDistinctPreservesType verifies a sequence of a concrete set type yields that type. Mixed sequences of
// Set are covered by TestDistinct.
func TestDistinctPreservesType(t *testing.T) {
	t.Parallel()

	first, second := NewWith(1, 2), NewWith(3)
	input := []*Map[int]{first, second, NewWith(2, 1), NewWith(3)}

	// slices.Equal only compiles if both slices are []*Map[int], and it compares the pointers.
	got := slices.Collect(Distinct(slices.Values(input)))
	if want := []*Map[int]{first, second}; !slices.Equal(got, want) {
		t.Errorf("Distinct(%v) = %v, want the first instances %v", input, got, want)
	}
}

func TestDistinctAcceptsChunk(t *testing.T) {
	t.Parallel()

	var count int
	for range Distinct(Chunk(NewWith(1, 2, 3), 2)) {
		count++
	}
	if count != 2 {
		t.Errorf("got %d chunks, want 2", count)
	}
}
