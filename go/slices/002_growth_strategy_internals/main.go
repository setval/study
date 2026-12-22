package main

import "fmt"

type triple struct {
	a, b, c int64
}

func trackGrowth[T any](n int) []int {
	var s []T
	var caps []int
	prev := cap(s) // prev = 0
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

// * caps: len=3 cap = 4 [1, 2, 3]
// ==
/*
 * s: len=0 cap = 0 []
 * caps: len=0 cap = 0 []
 * prev: 0
 * == step ==
 * s: len=1 cap = 1 [0]
 * prev: 1
 * caps: len=1 cap = 1 [1]
 *  * == step ==
 * s: len=2 cap = 2 [0 0]
 * prev: 2
 * caps: len=1 cap = 1 [1, 2]

 */

// [NOTE] Общая схема growslice (go1.27.1):
// 1. Если newLen > 2*oldCap -> сразу берём newcap = newLen (не удваиваем).
// 2. Иначе: oldCap < 256 -> newcap = oldCap*2; oldCap >= 256 -> newcap += (newcap + 3*256)/4 (плавно к ~1.25x).
// 3. Переводим newcap*sizeof(T) в байты и округляем вверх до size class аллокатора (8, 16, 24, 32, 48, 64, 80, 96, ...).
// 4. Делим обратно на sizeof(T) -> итоговый cap (может оказаться больше значения из формулы).

func main() {
	// byte (1 байт): первое выделение сразу 32 байта (32/1 = 32), реаллокаций до len=32 нет -> [32]
	fmt.Println("byte caps (0..32):", trackGrowth[byte](32))
	// int (8 байт): первое выделение 32 байта (32/8 = 4), дальше удвоение -> [4 8 16 32]
	fmt.Println("int caps (0..32):", trackGrowth[int](32))

	t := make([]triple, 256)                                               // len = 256 cap = 256
	t = append(t, triple{})                                                // 256 + (256+768)/4 = 512; 512*24 = 12288 байт (ровный size class) -> cap = 512
	fmt.Println("triple after 256 -> 257: len =", len(t), "cap =", cap(t)) // len = 257 cap = 512

	b := make([]byte, 256)
	b = append(b, 1) // 256 + (256+768)/4 = 512; 512*1 = 512 байт (ровный size class) -> cap = 512
	fmt.Println("byte after 256 -> 257: len =", len(b), "cap =", cap(b)) // len = 257 cap = 512

	s := make([]int, 2, 2)   // len = 2 cap = 2
	extra := make([]int, 10) // len = 10 cap = 10
	s = append(s, extra...) // newLen=12 > 2*oldCap(4) -> сразу newcap=12; 12*8=96 байт (ровный size class) -> cap = 12
	fmt.Println("int 2 + 10: len =", len(s), "cap =", cap(s)) // len = 12, cap = 12
}
