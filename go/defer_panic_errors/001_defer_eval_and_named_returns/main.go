package main

import "fmt"

type Box struct {
	V int
}

func (b Box) PrintVal() {
	fmt.Println("box val:", b.V)
}

func (b *Box) PrintPtr() {
	fmt.Println("box ptr:", b.V)
}

func f1() int {
	x := 1
	defer func() {
		x++
	}()
	return x
}

func f2() (x int) {
	x = 1
	defer func() {
		x++
	}()
	return x
}

func f3() (x int) {
	defer func(v int) {
		x += v
	}(x)
	x = 5
	return x
}

func f4() (x int) {
	defer func() {
		x += 10
	}()
	return 3
}

func evalOrder() {
	a := 1
	defer fmt.Println("arg:", a) // 1
	defer func() {
		fmt.Println("closure:", a) // работаем с переменной a перед return, в нашем случае будет 2
	}()

	b := Box{V: 10}
	defer b.PrintVal() // 10 - работаем с копией
	defer b.PrintPtr() // 20 - работаем с адресом где хранится переменная

	a = 2
	b.V = 20
	fmt.Println("body:", a, b.V) // 2 20
}

func main() {
	fmt.Println("f1:", f1()) // 1
	fmt.Println("f2:", f2()) // 2
	fmt.Println("f3:", f3()) // 5
	fmt.Println("f4:", f4()) // 13
	evalOrder()
}
