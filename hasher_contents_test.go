package sets

import (
	"cmp"
	"fmt"
	"hash/maphash"
	"testing"
)

func TestSetHasherNilElementContributes(t *testing.T) {
	t.Parallel()

	seed := maphash.MakeSeed()
	withNil := NewWith[any](nil, 1)
	withoutNil := NewWith[any](1)
	if hashSet[any](seed, withNil) == hashSet[any](seed, withoutNil) {
		t.Error("the nil element did not affect the hash")
	}
}

func BenchmarkSetHasher(b *testing.B) {
	seed := maphash.MakeSeed()

	for _, size := range []int{3, 1_000} {
		b.Run(fmt.Sprintf("SortedSet/int/%d", size), func(b *testing.B) {
			benchSetHasher(b, seed, genInts(size))
		})
		b.Run(fmt.Sprintf("SortedSet/string/%d", size), func(b *testing.B) {
			benchSetHasher(b, seed, genStrings(size))
		})
	}
}

// benchSetHasher measures hashing a SortedSet of elems, which iterates in the same order on every call.
func benchSetHasher[M cmp.Ordered](b *testing.B, seed maphash.Seed, elems []M) {
	s := NewSortedSetWith(elems...)
	b.ReportAllocs()
	for b.Loop() {
		hashSet[M](seed, s)
	}
}
