package entity

import (
	"iter"
	"maps"
	"slices"
)

func filterSeq[S iter.Seq[E], E any](s S, filter func(E) bool) S {
	return func(yield func(E) bool) {
		for e := range s {
			if filter(e) {
				if !yield(e) {
					break
				}
			}
		}
	}
}

func filterSeq2[S iter.Seq2[A, B], A, B any](s S, filter func(A, B) bool) S {
	return func(yield func(A, B) bool) {
		for a, b := range s {
			if filter(a, b) {
				if !yield(a, b) {
					break
				}
			}
		}
	}
}

func filterSlice[S ~[]E, E any](s S, filter func(E) bool) S {
	return slices.Collect(filterSeq(slices.Values(s), filter))
}

func filterMap[M ~map[K]V, K comparable, V any](m M, filter func(K, V) bool) M {
	return maps.Collect(filterSeq2(maps.All(m), filter))
}
