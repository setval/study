package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
)

type Payload struct {
	A []int `json:"a"`
	B []int `json:"b"`
	C []int `json:"c,omitempty"`
	D []int `json:"d,omitempty"`
}

func main() {
	var a []int
	b := []int{}
	c := make([]int, 0)
	d := make([]int, 0, 5)

	/*
		 * true, потому что массив не ициализирован
		* false мы инициализировали массив
		* false аналогично выше
		* false аналогично выше
	*/
	// [REVIEW] По выводу всё верно, но формулировка неточна: проверяется не «инициализация массива»,
	// а поле Data (указатель на backing array) в slice header. У b и c массив на куче не выделяется —
	// Data указывает на служебный ненулевой адрес runtime.zerobase, поэтому b != nil и c != nil.
	fmt.Printf("nil: a=%v b=%v c=%v d=%v\n", a == nil, b == nil, c == nil, d == nil)
	fmt.Printf("len/cap: a=%d/%d b=%d/%d c=%d/%d d=%d/%d\n",
		len(a), cap(a), len(b), cap(b), len(c), cap(c), len(d), cap(d)) // 0, 0, 0, 0 - у всех len, cap: 0, 0, 0, 5
	fmt.Printf("slices.Equal(a, b)=%v reflect.DeepEqual(a, b)=%v\n",
		slices.Equal(a, b), reflect.DeepEqual(a, b)) // true так как проверяет len, потом элементы в массиве. false, потому что у a nil, у b структура slice инициализированная
	// [REVIEW] По выводу верно, уточнение: slice header существует и у a, и у b.
	// reflect.DeepEqual возвращает false именно из-за проверки v1.IsNil() != v2.IsNil() (Data == nil vs runtime.zerobase).

	p := Payload{A: a, B: b, C: a, D: b}
	raw, err := json.Marshal(p)
	fmt.Printf("json: %s err=%v\n", raw, err)
	// c и d пропускаются, так как проверка по len, a = nil, b := []. ошибки не будет
	// [REVIEW] Мелкая неточность формата: в JSON будет {"a":null,"b":[]} err=<nil> (именно null, не nil).

	nums := []int{10, 20, 30} // len 3 cap 3
	nums = append(nums, 40)   // len 4 cap 6
	clear(nums[:2])
	fmt.Printf("after clear(nums[:2]): %v len=%d cap=%d\n", nums, len(nums), cap(nums)) // 0 0 30 40, len=4, cap = 6

	clear(a)                                                                       // true, слайс и так пустой, просто не будет очищать
	fmt.Printf("after clear(a): nil=%v len=%d cap=%d\n", a == nil, len(a), cap(a)) // true, 0, 0

	aClip := slices.Clip(a)
	dClip := slices.Clip(d)
	fmt.Printf("clip a: nil=%v len=%d cap=%d\n", aClip == nil, len(aClip), cap(aClip)) // true, слайс и так пустой там нечего уменьшат, соответственно не изменяется
	fmt.Printf("clip d: nil=%v len=%d cap=%d\n", dClip == nil, len(dClip), cap(dClip)) // false, так как уже был инициализирован. 0 0
	// [REVIEW] По выводу верно. Под капотом slices.Clip делает s[:len(s):len(s)], поэтому dClip сохраняет указатель Data
	// на исходный backing array (не становится nil). Важный нюанс: память массива на 5 int НЕ освобождается, пока жив dClip.
}
