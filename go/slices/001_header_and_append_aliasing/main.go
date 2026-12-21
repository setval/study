package main

import "fmt"

func mutate(s []int) {
	s[0] = 100
	s = append(s, 4)
	s[1] = 200
	fmt.Printf("inside mutate: %v len=%d cap=%d\n", s, len(s), cap(s))
}

func appendMore(s []int) {
	s = append(s, 5, 6)
	s[0] = 999
	fmt.Printf("inside appendMore: %v len=%d cap=%d\n", s, len(s), cap(s))
}

func main() {
	base := make([]int, 3, 4)
	base[0], base[1], base[2] = 1, 2, 3

	mutate(base)
	fmt.Printf("after mutate: %v len=%d cap=%d\n", base, len(base), cap(base))

	full := base[:cap(base)]
	fmt.Printf("full: %v len=%d cap=%d\n", full, len(full), cap(full))

	appendMore(base)
	fmt.Printf("after appendMore base: %v len=%d cap=%d\n", base, len(base), cap(base))
	fmt.Printf("after appendMore full: %v len=%d cap=%d\n", full, len(full), cap(full))

	window := base[1:2:2]
	window = append(window, 77)
	fmt.Printf("window: %v len=%d cap=%d\n", window, len(window), cap(window))
	fmt.Printf("final base: %v len=%d cap=%d\n", base, len(base), cap(base))
	fmt.Printf("final full: %v len=%d cap=%d\n", full, len(full), cap(full))
}
