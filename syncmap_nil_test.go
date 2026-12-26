package sets

import (
	"fmt"
	"hash/maphash"
	"slices"
	"testing"
)

func TestSyncMapNilElementIterator(t *testing.T) {
	t.Parallel()

	s := NewSyncMapWith[any](nil, 1)
	got := slices.Collect(s.Iterator)
	if len(got) != 2 || !slices.Contains(got, nil) || !slices.Contains(got, any(1)) {
		t.Errorf("Iterator yielded %#v, want nil and 1", got)
	}

	clone := s.Clone()
	if !clone.Contains(nil) || clone.Cardinality() != 2 {
		t.Errorf("Clone() = %v, want nil and 1", clone)
	}

	d, err := NewSyncMapWith[any](nil).MarshalJSON()
	if err != nil || string(d) != "[null]" {
		t.Errorf("MarshalJSON() = %s, %v, want [null]", d, err)
	}
}

// TestSyncMapNilElementInterfaceType covers an element type which is an interface other than any.
func TestSyncMapNilElementInterfaceType(t *testing.T) {
	t.Parallel()

	s := NewSyncMapWith[fmt.Stringer](nil)
	if got := slices.Collect(s.Iterator); len(got) != 1 || got[0] != nil {
		t.Errorf("Iterator yielded %#v, want nil", got)
	}
	if got, ok := s.Pop(); got != nil || !ok {
		t.Errorf("Pop() = %#v, %t, want nil, true", got, ok)
	}
}

func TestSyncMapNilElementPop(t *testing.T) {
	t.Parallel()

	s := NewSyncMapWith[any](nil)
	if got, ok := s.Pop(); got != nil || !ok {
		t.Errorf("Pop() = %#v, %t, want nil, true", got, ok)
	}
	if s.Contains(nil) || s.Cardinality() != 0 {
		t.Errorf("after Pop(), set = %v, want it empty", s)
	}
	if got, ok := s.Pop(); got != nil || ok {
		t.Errorf("Pop() of an empty set = %#v, %t, want nil, false", got, ok)
	}
}

// TestSyncMapTypedNilElement verifies a nil pointer held in an interface stays distinct from a nil interface.
func TestSyncMapTypedNilElement(t *testing.T) {
	t.Parallel()

	typed := any((*int)(nil))

	s := NewSyncMapWith(nil, typed)
	got := slices.Collect(s.Iterator)
	if len(got) != 2 || !slices.Contains(got, nil) || !slices.Contains(got, typed) {
		t.Errorf("Iterator yielded %#v, want nil and a nil *int", got)
	}

	if got, ok := NewSyncMapWith(typed).Pop(); got != typed || !ok {
		t.Errorf("Pop() = %#v, %t, want a nil *int, true", got, ok)
	}

	var hasher SetHasher[any]
	nilSet, typedSet := NewSyncMapWith[any](nil), NewSyncMapWith(typed)
	if hasher.Equal(nilSet, typedSet) || hasher.Equal(typedSet, nilSet) {
		t.Error("sets of nil and of a nil *int are Equal")
	}
	if got := len(slices.Collect(Distinct(slices.Values([]Set[any]{nilSet, typedSet})))); got != 2 {
		t.Errorf("Distinct yielded %d sets, want 2", got)
	}
}

func TestSetHasherNilElement(t *testing.T) {
	t.Parallel()

	m := NewWith[any](nil, 1)
	syncMap := NewSyncMapWith[any](nil, 1)

	var hasher SetHasher[any]
	for name, pair := range map[string][2]Set[any]{
		"Map, SyncMap":     {m, syncMap},
		"SyncMap, Map":     {syncMap, m},
		"SyncMap, SyncMap": {syncMap, syncMap},
	} {
		if !Equal(pair[0], pair[1]) {
			t.Errorf("Equal(%s) = false", name)
		}
		if !hasher.Equal(pair[0], pair[1]) {
			t.Errorf("SetHasher.Equal(%s) = false", name)
		}
	}

	seed := maphash.MakeSeed()
	if hashSet[any](seed, m) != hashSet[any](seed, syncMap) {
		t.Error("equal sets holding nil hash differently")
	}

	for _, input := range [][]Set[any]{{m, syncMap}, {syncMap, m}} {
		if got := slices.Collect(Distinct(slices.Values(input))); !slices.Equal(got, input[:1]) {
			t.Errorf("Distinct(%v) = %v, want only the first", input, got)
		}
	}
}
