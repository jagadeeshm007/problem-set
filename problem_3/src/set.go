package generic

import "iter"

// Set is an unordered collection of unique values.
// The zero value is an empty set ready to use: `var s Set[int]; s.Add(1)` must work.
type Set[T comparable] struct {
	// TODO: your fields
}

// NewSet returns a set containing items.
func NewSet[T comparable](items ...T) *Set[T] {
	// TODO: implement
	return &Set[T]{}
}

// Add inserts v and reports whether it was newly added.
func (s *Set[T]) Add(v T) bool {
	// TODO: implement
	return false
}

// Remove deletes v and reports whether it was present.
func (s *Set[T]) Remove(v T) bool {
	// TODO: implement
	return false
}

// Has reports whether v is in the set.
func (s *Set[T]) Has(v T) bool {
	// TODO: implement
	return false
}

// Len returns the number of elements.
func (s *Set[T]) Len() int {
	// TODO: implement
	return 0
}

// Union returns a NEW set with the elements of s and other.
func (s *Set[T]) Union(other *Set[T]) *Set[T] {
	// TODO: implement
	return &Set[T]{}
}

// Intersect returns a NEW set with the elements present in both.
func (s *Set[T]) Intersect(other *Set[T]) *Set[T] {
	// TODO: implement
	return &Set[T]{}
}

// All returns an iterator over the elements (any order), for use with
// `for v := range s.All() { ... }`. It must stop when the loop body breaks.
func (s *Set[T]) All() iter.Seq[T] {
	// TODO: implement
	return func(yield func(T) bool) {}
}
