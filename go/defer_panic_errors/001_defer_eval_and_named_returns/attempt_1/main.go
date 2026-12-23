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
	defer fmt.Println("arg:", a) // 2 // [REVIEW] Будет 1: аргументы defer вычисляются сразу в момент регистрации defer (когда a == 1), а не при выходе из функции.
	defer func() {
		fmt.Println("closure:", a) // 1 // [REVIEW] Будет 2: замыкание захватывает переменную a по ссылке и читает её значение в момент выполнения defer (после a = 2).
	}()

	b := Box{V: 10}
	defer b.PrintVal() // 10
	defer b.PrintPtr() // 20

	a = 2
	b.V = 20
	fmt.Println("body:", a, b.V) // 2 20
}

func main() {
	fmt.Println("f1:", f1()) // 1
	fmt.Println("f2:", f2()) // 2
	fmt.Println("f3:", f3()) // 5
	fmt.Println("f4:", f4()) // 10 // [REVIEW] Будет 13: по спецификации Go `return 3` сначала присваивает 3 именованному возврату x, и только потом выполняется defer (`x += 10`).
	evalOrder()
}
