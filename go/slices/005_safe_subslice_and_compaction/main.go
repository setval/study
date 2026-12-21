package main

import "fmt"

// CopyWindow returns an independent copy of src[start:end].
func CopyWindow[T any](src []T, start, end int) []T {
	// TODO: implement
	return nil
}

// BoundedWindow returns a zero-allocation view of src[start:end]
// whose capacity prevents append from overwriting src[end:].
func BoundedWindow[T any](src []T, start, end int) []T {
	// TODO: implement
	return nil
}

// CompactInPlace filters s in place, zeroes discarded tail elements,
// trims excess capacity, and preserves nil vs empty semantics.
func CompactInPlace[T any](s []T, keep func(T) bool) []T {
	// TODO: implement
	return nil
}

// EnsureNonNil returns a non-nil empty slice when s is nil,
// or s itself otherwise.
func EnsureNonNil[T any](s []T) []T {
	// TODO: implement
	return nil
}

func main() {
	fmt.Println("implement functions above and test your solution")
}
