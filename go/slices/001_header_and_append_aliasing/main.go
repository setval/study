package main

import "fmt"

func mutate(s []int) {
	// len = 3 cap = 4 [1, 2, 3]
	s[0] = 100
	// len = 3 cap = 4 [100, 2, 3]
	s = append(s, 4)
	// len = 4 cap = 4 [100, 200, 3, 4]
	s[1] = 200
	fmt.Printf("inside mutate: %v len=%d cap=%d\n", s, len(s), cap(s)) // len = 4 cap = 4 [100, 200, 3, 4]
}

func appendMore(s []int) {
	// len = 3 cap = 4 [100, 200, 3 | 4]
	s = append(s, 5, 6)
	// len = 5, cap = 8 [100, 200, 3, 5, 6]
	// [REVIEW] Потерян элемент 3: len=5 правильно, но в массиве записано 4 элемента. append копирует все len(s)=3 элементов ([100, 200, 3]) и дописывает 5, 6 — получится [100, 200, 3, 5, 6] (и соответственно на стр. 20 тоже).
	s[0] = 999
	fmt.Printf("inside appendMore: %v len=%d cap=%d\n", s, len(s), cap(s)) // len = 5, cap = 8 [999, 200, 3Б 5, 6]
}

func main() {
	base := make([]int, 3, 4) // len=3 cap = 4
	base[0], base[1], base[2] = 1, 2, 3
	// base: len = 3 cap = 4 [1, 2, 3]

	mutate(base)
	fmt.Printf("after mutate: %v len=%d cap=%d\n", base, len(base), cap(base)) // len = 3 cap = 4 [100, 200, 3 | 4] в базовом массиве 4 значения, но выводится 3, так как len = 3

	full := base[:cap(base)]
	fmt.Printf("full: %v len=%d cap=%d\n", full, len(full), cap(full)) // len = 4 cap 4 [100, 200, 3, 4]

	appendMore(base)
	fmt.Printf("after appendMore base: %v len=%d cap=%d\n", base, len(base), cap(base)) // len = 3 cap = 4 [100, 200, 3 | 4]
	fmt.Printf("after appendMore full: %v len=%d cap=%d\n", full, len(full), cap(full)) // len = 4 cap 4 [100, 200, 3, 4]

	window := base[1:2:2]                                                      // len=1 cap=1 [200]
	window = append(window, 77)                                                // len = 2 cap = 2 [200, 77]
	fmt.Printf("window: %v len=%d cap=%d\n", window, len(window), cap(window)) // len = 2 cap = 2 [200, 77]
	fmt.Printf("final base: %v len=%d cap=%d\n", base, len(base), cap(base))   // len = 3 cap = 4 [100, 200, 3 | 4]
	fmt.Printf("final full: %v len=%d cap=%d\n", full, len(full), cap(full))   // len = 4 cap 4 [100, 200, 3, 4]
}
