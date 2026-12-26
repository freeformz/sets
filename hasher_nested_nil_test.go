//go:build !purego || go1.27

package sets

import (
	"hash/maphash"
	"slices"
	"testing"
)

// On Go 1.25 and 1.26, the purego implementation of hash/maphash panics on nested nil interfaces.
func TestSetHasherNestedNilInterface(t *testing.T) {
	t.Parallel()

	type row struct{ V any }
	var r row
	nested := row{V: [2]any{1, nil}}
	a := NewWith(r, nested)
	b := NewWith(nested, r)

	seed := maphash.MakeSeed()
	if hashSet[row](seed, a) != hashSet[row](seed, b) {
		t.Error("equal sets holding nested nil interfaces hash differently")
	}

	input := []*Map[row]{a, b}
	if got := slices.Collect(Distinct(slices.Values(input))); !slices.Equal(got, input[:1]) {
		t.Errorf("Distinct(%v) = %v, want only the first set", input, got)
	}
}
