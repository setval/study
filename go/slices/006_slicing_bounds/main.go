package main

import "fmt"

func trySlice(label string, fn func() []int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC: %v\n", label, r)
		}
	}()
	res := fn()
	fmt.Printf("%s: %v len=%d cap=%d\n", label, res, len(res), cap(res))
}

func main() {
	raw := []int{10, 20, 30, 40, 50, 60} // len = 6, cap = 6
	s := raw[:3]                         // len = 3, cap = 6, [10, 20, 30]

	fmt.Printf("base s: %v len=%d cap=%d\n", s, len(s), cap(s)) // len = 3, cap = 6, [10, 20, 30]

	trySlice("s[:]", func() []int { return s[:] })         // len = 3 cap=6, [10, 20, 30]
	trySlice("s[1:]", func() []int { return s[1:] })       // len=2, cap=5 [20, 30]
	trySlice("s[:5]", func() []int { return s[:5] })       // len=5, cap=6 [10, 20, 30, 40, 50]
	trySlice("s[3:3]", func() []int { return s[3:3] })     // len=0 cap=3 []
	trySlice("s[4:6]", func() []int { return s[4:6] })     // len=2 cap=2 [50, 60]
	trySlice("s[4:]", func() []int { return s[4:] })       // panic
	trySlice("s[2:5:5]", func() []int { return s[2:5:5] }) // len=3 cap=3 [30, 40, 50]
	trySlice("s[2:4:6]", func() []int { return s[2:4:6] }) // len=2 cap=4 [30, 40]
	a, b, c := 2, 5, 4
	trySlice("s[2:5:4]", func() []int { return s[a:b:c] }) //panic
	trySlice("s[:7]", func() []int { return s[:7] })       // panic
	trySlice("s[6:6]", func() []int { return s[6:6] })     // len = 0 cap = 0 []
}
