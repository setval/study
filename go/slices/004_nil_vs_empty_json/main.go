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

	fmt.Printf("nil: a=%v b=%v c=%v d=%v\n", a == nil, b == nil, c == nil, d == nil)
	fmt.Printf("len/cap: a=%d/%d b=%d/%d c=%d/%d d=%d/%d\n",
		len(a), cap(a), len(b), cap(b), len(c), cap(c), len(d), cap(d))
	fmt.Printf("slices.Equal(a, b)=%v reflect.DeepEqual(a, b)=%v\n",
		slices.Equal(a, b), reflect.DeepEqual(a, b))

	p := Payload{A: a, B: b, C: a, D: b}
	raw, err := json.Marshal(p)
	fmt.Printf("json: %s err=%v\n", raw, err)

	nums := []int{10, 20, 30}
	nums = append(nums, 40)
	clear(nums[:2])
	fmt.Printf("after clear(nums[:2]): %v len=%d cap=%d\n", nums, len(nums), cap(nums))

	clear(a)
	fmt.Printf("after clear(a): nil=%v len=%d cap=%d\n", a == nil, len(a), cap(a))

	aClip := slices.Clip(a)
	dClip := slices.Clip(d)
	fmt.Printf("clip a: nil=%v len=%d cap=%d\n", aClip == nil, len(aClip), cap(aClip))
	fmt.Printf("clip d: nil=%v len=%d cap=%d\n", dClip == nil, len(dClip), cap(dClip))
}
