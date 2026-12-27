package sets

import (
	"math"
	"testing"
)

// TestPredicatesNaN verifies that Equal, Disjoint, Subset and Superset match elements with ==: NaN matches
// nothing, not even itself, while -0 and +0 match. The results must not depend on the set implementations.
func TestPredicatesNaN(t *testing.T) {
	t.Parallel()

	nan, negZero := math.NaN(), math.Copysign(0, -1)
	tests := map[string]struct {
		a, b                   []float64
		disjoint, aSubB, bSubA bool
	}{
		"singleton NaNs":             {a: []float64{nan}, b: []float64{nan}, disjoint: true},
		"shared value after NaN":     {a: []float64{nan, 1}, b: []float64{nan, 1}},
		"no shared value after NaN":  {a: []float64{nan, 1}, b: []float64{nan, 2}, disjoint: true},
		"NaN only in the larger set": {a: []float64{1}, b: []float64{nan, 1}, aSubB: true},
		"signed zeros":               {a: []float64{negZero}, b: []float64{0}, aSubB: true, bSubA: true},
	}

	for name, test := range tests {
		am, bm := NewWith(test.a...), NewWith(test.b...)
		as, bs := NewSortedSetWith(test.a...), NewSortedSetWith(test.b...)
		for types, pair := range map[string][2]Set[float64]{
			"Map, Map":             {am, bm},
			"Map, SortedSet":       {am, bs},
			"SortedSet, Map":       {as, bm},
			"SortedSet, SortedSet": {as, bs},
		} {
			t.Run(name+"/"+types, func(t *testing.T) {
				a, b := pair[0], pair[1]
				for _, check := range []struct {
					call      string
					got, want bool
				}{
					{"Equal(a, b)", Equal(a, b), test.aSubB && test.bSubA},
					{"Equal(b, a)", Equal(b, a), test.aSubB && test.bSubA},
					{"Disjoint(a, b)", Disjoint(a, b), test.disjoint},
					{"Disjoint(b, a)", Disjoint(b, a), test.disjoint},
					{"Subset(a, b)", Subset(a, b), test.aSubB},
					{"Subset(b, a)", Subset(b, a), test.bSubA},
					{"Superset(a, b)", Superset(a, b), test.bSubA},
					{"Superset(b, a)", Superset(b, a), test.aSubB},
				} {
					if check.got != check.want {
						t.Errorf("%s = %t, want %t (a = %v, b = %v)", check.call, check.got, check.want, a, b)
					}
				}
			})
		}
	}
}

// TestEqualOrderedNaN verifies that EqualOrdered compares elements with cmp.Compare, unlike Equal: NaNs at
// corresponding positions match.
func TestEqualOrderedNaN(t *testing.T) {
	t.Parallel()

	nan, negZero := math.NaN(), math.Copysign(0, -1)
	ordered := NewOrderedWith(nan, negZero, 1)
	sorted := NewSortedSetWith(nan, 0, 1)

	for name, pair := range map[string][2]OrderedSet[float64]{
		"Ordered, Ordered":     {ordered, NewOrderedWith(nan, 0, 1)},
		"Ordered, SortedSet":   {ordered, sorted},
		"SortedSet, Ordered":   {sorted, ordered},
		"SortedSet, SortedSet": {sorted, NewSortedSetWith(nan, negZero, 1)},
	} {
		if !EqualOrdered(pair[0], pair[1]) {
			t.Errorf("EqualOrdered(%s) = false for %v and %v", name, pair[0], pair[1])
		}
	}

	if moved := NewOrderedWith(0, nan, 1); EqualOrdered[float64](moved, sorted) {
		t.Errorf("EqualOrdered = true for %v and %v, which hold NaN at different positions", moved, sorted)
	}
}
