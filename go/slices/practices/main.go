package main

import "fmt"

func printSlice[T any](s []T, prefixes ...string) {
	prefix := ""
	if len(prefixes) > 0 {
		prefix = " " + prefixes[0] + ":"
	}
	fmt.Printf("%s slice=%v len=%d cap=%d\n", prefix, s, len(s), cap(s))
}

// len = high - low
// cap = cap(base) - low
// если задан max: cap = max - low
// 0 ≤ low ≤ high ≤ max ≤ cap(s)

func main() {
	base := []int{1, 2, 3, 4} // len=4, cap=4
	printSlice(base, "base")
	s1 := base[1:3] // len=3-1=2 cap=4-1=3
	printSlice(s1, "low:high")
	s2 := base[1:3:3] // len = 2; cap = 3 - 1 = 2
	printSlice(s2, "low:high:max")
	s3 := base[1:3:4] // len = 2; cap = 4 - 1 = 3
	printSlice(s3, "low:high:max")
	s4 := base[:2] // len = 2-0 = 2; cap = 4 - 0 = 4
	printSlice(s4, ":high")
	s5 := base[:2:3] // len=2, cap = 3-0 = 3
	printSlice(s5, ":high:max")
	s6 := base[1:] // len = 4-1 = 3; cap= 4 - 1 = 3
	printSlice(s6, "min:")
	s7 := base[:] // len = 4 - 0 = 4; cap = 4 - 0 = 4
	printSlice(s7, ":")
	s8 := base[0:0] // len = 0 - 0 = 0; cap = 4 - 0 = 4;
	printSlice(s8, "0:0")
	s9 := base[0:0:0] // len = 0 - 0 = 0; cap = 0 - 0 = 0
	printSlice(s9)
	s9 = append(s9, 10)
	printSlice(s9, "append 10")
	printSlice(base)

	fmt.Println("=====")
	s10 := base[0:0:1] // len = 0; cap = 1
	printSlice(s10, "s10")
	s10 = append(s10, 11)
	printSlice(base)

	s11 := base[0:1:2] // len = 1; cap = 1
	printSlice(s11, "s11")
	s11 = append(s11, 12)
	printSlice(base)
}
