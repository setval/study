package main

import "fmt"

type triple struct {
	a, b, c int64
}

func trackGrowth[T any](n int) []int {
	var s []T
	var caps []int
	prev := cap(s)
	var zero T
	for range n {
		s = append(s, zero)
		if cap(s) != prev {
			prev = cap(s)
			caps = append(caps, prev)
		}
	}
	return caps
}

func main() {
	fmt.Println("byte caps (0..32):", trackGrowth[byte](32))
	fmt.Println("int caps (0..32):", trackGrowth[int](32))

	t := make([]triple, 256)
	t = append(t, triple{})
	fmt.Println("triple after 256 -> 257: len =", len(t), "cap =", cap(t))

	b := make([]byte, 256)
	b = append(b, 1)
	fmt.Println("byte after 256 -> 257: len =", len(b), "cap =", cap(b))

	s := make([]int, 2, 2)
	extra := make([]int, 10)
	s = append(s, extra...)
	fmt.Println("int 2 + 10: len =", len(s), "cap =", cap(s))
}
