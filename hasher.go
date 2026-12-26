package sets

import (
	"hash/maphash"
	"iter"
	"reflect"
	"slices"
)

// SetHasher hashes and compares sets by their contents, so a set can be used as an element of a
// hash-based data structure. Set values are otherwise compared by identity: two *Map values
// holding the same elements are different keys of a built-in map. SetHasher's zero value is ready
// to use and it has no state.
//
// It implements the maphash.Hasher interface added in Go 1.27 for Set[M] values. The interface is
// structural, so SetHasher itself does not require Go 1.27.
//
// Equality is that of the Equal function: sets are equal when they hold the same elements, whatever
// their implementation or iteration order. Ordered sets that differ only in order therefore hash
// alike; use EqualOrdered if order matters to you.
//
// SetHasher relies on Go's == for element equality. A custom Set that uses a different equivalence
// (case-insensitive strings, for example) can report two sets as Equal that hash differently, which
// breaks the maphash.Hasher contract.
//
// A set containing an element unequal to itself, such as NaN, compares unequal even to itself.
// Don't use such sets as keys: a lookup will never find them. Their hashes are stable for a given
// seed, but only the count of such elements contributes to the hash, so collisions are likely.
//
// Hash and Equal panic if given a nil Set or one holding a nil pointer.
//
// A set's hash changes when its elements do, so a set must not be modified while it is held in a
// hash-based data structure: it would no longer be found. Clone it first if it needs to change.
type SetHasher[M comparable] struct{}

// Hash adds the contents of s to the data hashed by h, at the cost of iterating s and hashing each
// element. It reads s only through Iterator. Concurrent calls are safe if s supports concurrent
// iteration and each call has its own maphash.Hash, or access to a shared one is synchronized.
func (SetHasher[M]) Hash(h *maphash.Hash, s Set[M]) {
	hashContents(h, s)
}

// hashContents hashes s and reports whether it can match another set in Distinct.
func hashContents[M comparable](h *maphash.Hash, s Set[M]) (canMatch bool) {
	mustNotBeNil(s)
	var sub maphash.Hash
	sub.SetSeed(h.Seed())

	// XOR combines the element hashes independently of iteration order.
	var accum, irreflexive uint64
	for m := range s.Iterator {
		// WriteComparable randomizes the hash of values unequal to themselves, so count them instead.
		if m != m {
			irreflexive++
			continue
		}
		sub.Reset()
		// WriteComparable panics on a nil interface in Go 1.25 and 1.26 with -tags purego, so write a marker.
		if any(m) == nil {
			sub.WriteByte(0)
		} else {
			maphash.WriteComparable(&sub, m)
		}
		accum ^= sub.Sum64()
	}
	maphash.WriteComparable(h, accum)
	if irreflexive > 0 {
		maphash.WriteComparable(h, irreflexive)
	}
	return irreflexive == 0
}

// Equal reports whether x and y contain the same elements. See the package-level Equal function.
func (SetHasher[M]) Equal(x, y Set[M]) bool {
	mustNotBeNil(x)
	mustNotBeNil(y)
	return Equal(x, y)
}

// mustNotBeNil panics if s is a nil Set or holds a nil pointer. Some implementations would otherwise
// treat a nil pointer as an empty set while others would fail obscurely.
func mustNotBeNil[M comparable](s Set[M]) {
	if v := reflect.ValueOf(s); !v.IsValid() || v.Kind() == reflect.Pointer && v.IsNil() {
		panic("sets: SetHasher: nil Set")
	}
}

// Distinct returns an iterator over the sets in seq, skipping any set Equal to one already yielded.
// It yields the first occurrence of each distinct set in input order and preserves the set type of
// seq: a sequence of *Map[int] yields *Map[int] values. The limits of SetHasher apply. Iteration
// panics on reaching a nil set.
//
// Distinct reads seq lazily. Until iteration ends, it retains a reference to the first occurrence
// of each distinct set that can match a later input. Memory use can grow without bound as new
// distinct sets arrive. A set containing an element unequal to itself, such as NaN, can never
// match, so Distinct yields it every time without comparing or retaining it.
//
// Do not modify input sets or reuse them for new contents during iteration, even after Distinct
// yields them. Changing a yielded set can make a later duplicate appear new. Use s.Clone() if you
// need a mutable copy of s.
func Distinct[K comparable, S Set[K]](seq iter.Seq[S]) iter.Seq[S] {
	return func(yield func(S) bool) {
		var hasher SetHasher[K]
		seed := maphash.MakeSeed()
		seen := make(map[uint64][]S)

		for s := range seq {
			var h maphash.Hash
			h.SetSeed(seed)
			// Storing unmatchable sets with the same hash would lead to quadratic scans.
			if hashContents(&h, s) {
				key := h.Sum64()

				// Sets with the same hash aren't necessarily equal.
				isS := func(other S) bool { return hasher.Equal(other, s) }
				if slices.ContainsFunc(seen[key], isS) {
					continue
				}
				seen[key] = append(seen[key], s)
			}
			if !yield(s) {
				return
			}
		}
	}
}
