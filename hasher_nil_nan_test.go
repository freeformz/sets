package sets

import (
	"hash/maphash"
	"math"
	"slices"
	"testing"
)

// TestSetHasherNaN verifies that sets holding NaN are never Equal, even though SortedSet.Contains matches NaN, and
// that they nevertheless hash repeatably.
func TestSetHasherNaN(t *testing.T) {
	t.Parallel()

	m := NewWith(1, math.NaN())
	sorted := NewSortedSetWith(1, math.NaN())

	var hasher SetHasher[float64]
	for name, pair := range map[string][2]Set[float64]{
		"Map, SortedSet":       {m, sorted},
		"SortedSet, Map":       {sorted, m},
		"SortedSet, SortedSet": {sorted, sorted},
		"Map, Locked":          {m, NewLockedWrapping[float64](sorted)},
	} {
		if Equal(pair[0], pair[1]) {
			t.Errorf("Equal(%s) = true", name)
		}
		if hasher.Equal(pair[0], pair[1]) {
			t.Errorf("SetHasher.Equal(%s) = true", name)
		}
	}

	seed := maphash.MakeSeed()
	want := hashSet[float64](seed, m)
	for range 10 {
		if got := hashSet[float64](seed, m); got != want {
			t.Fatalf("Map: hash = %x, want %x", got, want)
		}
		if got := hashSet[float64](seed, sorted); got != want {
			t.Fatalf("SortedSet: hash = %x, want %x", got, want)
		}
	}

	if hashSet[float64](seed, NewWith(1.0)) == want {
		t.Error("the NaN element did not affect the hash")
	}
	if hashSet[float64](seed, NewWith(1, math.NaN(), math.NaN())) == want {
		t.Error("the number of NaN elements did not affect the hash")
	}

	// The sets hash alike, yet Distinct must keep them all.
	input := []Set[float64]{m, sorted, m}
	if got := slices.Collect(Distinct(slices.Values(input))); !slices.Equal(got, input) {
		t.Errorf("Distinct(%v) = %v, want all of the sets", input, got)
	}
}

// cardinalityCounter counts calls to Cardinality, which Equal makes on both sets when comparing them. Embedding
// Set hides any optional interfaces of the wrapped set.
type cardinalityCounter struct {
	Set[float64]
	calls *int
}

func (s cardinalityCounter) Cardinality() int {
	*s.calls++
	return s.Set.Cardinality()
}

// TestDistinctDoesNotCompareNaNSets verifies sets which can't match aren't compared with each other, which would
// take quadratic time as they all hash alike.
func TestDistinctDoesNotCompareNaNSets(t *testing.T) {
	t.Parallel()

	const n = 10
	for name, test := range map[string]struct {
		elem    float64
		want    int
		compare bool
	}{
		"NaN":    {elem: math.NaN(), want: n},
		"number": {elem: 1, want: 1, compare: true}, // shows that comparisons are counted
	} {
		var calls int
		var input []Set[float64]
		for range n {
			input = append(input, cardinalityCounter{NewWith(test.elem), &calls})
		}

		var yielded int
		for range Distinct(slices.Values(input)) {
			yielded++
		}
		if yielded != test.want {
			t.Errorf("%s: yielded %d sets, want %d", name, yielded, test.want)
		}
		if got := calls > 0; got != test.compare {
			t.Errorf("%s: %d calls to Cardinality, want any: %t", name, calls, test.compare)
		}
	}
}

// TestSetHasherNaNInStruct covers an element which only holds a NaN.
func TestSetHasherNaNInStruct(t *testing.T) {
	t.Parallel()

	type point struct{ X float64 }

	s := NewWith(point{math.NaN()})
	seed := maphash.MakeSeed()
	want := hashSet[point](seed, s)
	for range 10 {
		if got := hashSet[point](seed, s); got != want {
			t.Fatalf("hash = %x, want %x", got, want)
		}
	}
}

// mustPanicNilSet fails the test unless f panics because of a nil set.
func mustPanicNilSet(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if got, want := recover(), "sets: SetHasher: nil Set"; got != want {
			t.Errorf("%s: recovered %v, want panic %q", name, got, want)
		}
	}()
	f()
}

func TestSetHasherNil(t *testing.T) {
	t.Parallel()

	var hasher SetHasher[int]
	valid := New[int]()
	for name, s := range map[string]Set[int]{
		"nil interface": nil,
		"Map":           (*Map[int])(nil),
		"SyncMap":       (*SyncMap[int])(nil),
		"Locked":        (*Locked[int])(nil),
		"Ordered":       (*Ordered[int])(nil),
		"LockedOrdered": (*LockedOrdered[int])(nil),
		"SortedSet":     (*SortedSet[int])(nil),
		"BitSet":        (*BitSet[int])(nil),
	} {
		mustPanicNilSet(t, name+": Hash", func() { hashSet(maphash.MakeSeed(), s) })
		mustPanicNilSet(t, name+": Equal(nil, set)", func() { hasher.Equal(s, valid) })
		mustPanicNilSet(t, name+": Equal(set, nil)", func() { hasher.Equal(valid, s) })

		seq := Distinct(slices.Values([]Set[int]{valid, s}))
		mustPanicNilSet(t, name+": Distinct", func() {
			for range seq {
			}
		})
	}
}

// TestSetHasherValueImplementation verifies that a Set which isn't a pointer isn't mistaken for a nil one.
func TestSetHasherValueImplementation(t *testing.T) {
	t.Parallel()

	type valueSet struct{ *Map[int] }

	var hasher SetHasher[int]
	s := valueSet{NewWith(1)}
	hashSet[int](maphash.MakeSeed(), s)
	if !hasher.Equal(s, s) {
		t.Error("a set is not Equal to itself")
	}
}
