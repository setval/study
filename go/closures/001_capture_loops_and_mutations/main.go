package main

import "fmt"

type box struct {
	v int
}

func (b box) getValue() int {
	return b.v
}

func (b *box) getPtr() int {
	return b.v
}

func makeCounter(start int) func() int {
	n := start
	return func() int {
		n++
		return n
	}
}

func sharedAndShadow() {
	x := 10
	f1 := func() int { return x }
	f2 := func(x int) func() int {
		return func() int { return x }
	}(x)
	x = 20
	fmt.Println("shared:", f1(), f2())
}

func loopShort() {
	var fns []func() int
	for i := 0; i < 3; i++ {
		fns = append(fns, func() int { return i })
	}
	fmt.Println("loop_short:", fns[0](), fns[1](), fns[2]())
}

func loopOuter() {
	var fns []func() int
	var i int
	for i = 0; i < 3; i++ {
		fns = append(fns, func() int { return i })
	}
	fmt.Println("loop_outer:", fns[0](), fns[1](), fns[2]())
}

func rangeLoop() {
	nums := []int{10, 20, 30}
	var fns []func() int
	for _, v := range nums {
		v := v
		fns = append(fns, func() int { return v })
	}
	nums[0] = 99
	fmt.Println("range_loop:", fns[0](), fns[1](), fns[2]())
}

func counterTest() {
	c1 := makeCounter(0)
	c2 := makeCounter(10)
	fmt.Println("counter:", c1(), c1(), c2(), c1())
}

func methodValues() {
	b := box{v: 1}
	byVal := b.getValue
	byPtr := b.getPtr
	byClosure := func() int { return b.v }
	b.v = 42
	fmt.Println("method_val:", byVal(), byPtr(), byClosure())
}

func main() {
	sharedAndShadow()
	loopShort()
	loopOuter()
	rangeLoop()
	counterTest()
	methodValues()
}
