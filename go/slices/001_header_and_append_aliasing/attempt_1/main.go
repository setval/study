package main

import "fmt"

func mutate(s []int) {
	s[0] = 100                                                         // [100, 2, 3, empty]
	s = append(s, 4)                                                   // [100, 2, 3, 4]
	s[1] = 200                                                         // [100, 200, 3, 4]
	fmt.Printf("inside mutate: %v len=%d cap=%d\n", s, len(s), cap(s)) // len=4, cap=4
}

func appendMore(s []int) {
	// [100, 200, 3, 4], len=3, cap=4
	s = append(s, 5, 6)
	// [100, 200, 3, 4, 5, 6], len=6, cap=8, меняется массив
	// [REVIEW] Неверно: append добавляет элементы начиная с len(s)=3, а не с cap(s)=4. При реаллокации копируются только len(s) элементов ([100, 200, 3]), элемент 4 за пределами len не входит в s. Перепроверь длину и содержимое ниже.
	s[0] = 999
	// [999, 200, 3, 4, 5, 6], len=6, cap=8
	fmt.Printf("inside appendMore: %v len=%d cap=%d\n", s, len(s), cap(s))
}

func main() {
	base := make([]int, 3, 4)           // создали слайс len=3, cap=4
	base[0], base[1], base[2] = 1, 2, 3 // [1, 2, 3; empty (не null)]

	mutate(base)
	fmt.Printf("after mutate: %v len=%d cap=%d\n", base, len(base), cap(base)) // [100, 200, 3], 4 есть, но не выводится так как len=3, len=3, cap=4

	// cap(base) = 4
	full := base[:cap(base)] // [0:4)
	// full = [100, 200, 3, 4]
	fmt.Printf("full: %v len=%d cap=%d\n", full, len(full), cap(full)) // full = [100, 200, 3, 4], len=4, cap=4

	appendMore(base)
	fmt.Printf("after appendMore base: %v len=%d cap=%d\n", base, len(base), cap(base)) // [100, 200, 3, 4], len=3, cap=4
	// [REVIEW] Вывод %v печатает только элементы 0..len-1 ([100 200 3]), а не весь backing array с 4 (как ты верно отметил выше на стр. 26). То же самое на стр. 41.
	fmt.Printf("after appendMore full: %v len=%d cap=%d\n", full, len(full), cap(full)) // [100, 200, 3, 4], len=4, cap=4

	window := base[1:2:2] // [200, empty] len=1, cap = 2
	// [REVIEW] Неверно вычислен cap: в s[low:high:max] cap = max - low = 2 - 1 = 1, а не 2. Из-за этого len == cap == 1, и append на стр. 38 аллоцирует новый backing array (cap=2), не перезаписывая base[2] / full[2].
	window = append(window, 77)
	// [200, 77], len=2, cap=2
	fmt.Printf("window: %v len=%d cap=%d\n", window, len(window), cap(window)) // [200, 77], len=2, cap=2
	fmt.Printf("final base: %v len=%d cap=%d\n", base, len(base), cap(base))   // [100, 200, 3, 4], len=3, cap=4
	fmt.Printf("final full: %v len=%d cap=%d\n", full, len(full), cap(full))   // [100, 200, 3, 4], len=4, cap=4
}
