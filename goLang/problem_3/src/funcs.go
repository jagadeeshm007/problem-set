// Package generic is a small toolkit of type-safe generic helpers and containers.
package generic

// Number is satisfied by any type whose underlying type is one of these.
// The ~ means "underlying type", so `type Celsius float64` also qualifies.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Map returns a new slice with f applied to every element of s.
func Map[T, U any](s []T, f func(T) U) []U {
	// TODO: implement
	return nil
}

// Filter returns a new slice with the elements of s for which keep returns true.
// It must NOT modify s.
func Filter[T any](s []T, keep func(T) bool) []T {
	// TODO: implement
	return nil
}

// Reduce folds s into a single value, starting from init.
func Reduce[T, A any](s []T, init A, f func(acc A, v T) A) A {
	// TODO: implement
	return init
}

// GroupBy buckets elements by key, preserving their order within each bucket.
func GroupBy[T any, K comparable](s []T, key func(T) K) map[K][]T {
	// TODO: implement
	return nil
}

// Sum adds up any slice of numbers.
func Sum[T Number](s []T) T {
	// TODO: implement
	var zero T
	return zero
}
