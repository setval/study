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
	raw := []int{10, 20, 30, 40, 50, 60}
	s := raw[:3] // len=3, cap=6

	fmt.Printf("base s: %v len=%d cap=%d\n", s, len(s), cap(s))

	trySlice("s[:]", func() []int { return s[:] })
	trySlice("s[1:]", func() []int { return s[1:] })
	trySlice("s[:5]", func() []int { return s[:5] })
	trySlice("s[3:3]", func() []int { return s[3:3] })
	trySlice("s[4:6]", func() []int { return s[4:6] })
	trySlice("s[4:]", func() []int { return s[4:] })
	trySlice("s[2:5:5]", func() []int { return s[2:5:5] })
	trySlice("s[2:4:6]", func() []int { return s[2:4:6] })
	a, b, c := 2, 5, 4
	trySlice("s[2:5:4]", func() []int { return s[a:b:c] })
	trySlice("s[:7]", func() []int { return s[:7] })
	trySlice("s[6:6]", func() []int { return s[6:6] })
}
