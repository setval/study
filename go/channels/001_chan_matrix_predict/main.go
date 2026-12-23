package main

import (
	"fmt"
	"time"
)

func caseA() {
	var ch chan int
	fmt.Println("len:", len(ch), "cap:", cap(ch))

	select {
	case v, ok := <-ch:
		fmt.Println("recv:", v, ok)
	case ch <- 1:
		fmt.Println("sent")
	default:
		fmt.Println("default")
	}
}

func caseB() {
	ch := make(chan int, 2)
	ch <- 10
	ch <- 20
	close(ch)

	fmt.Println("len:", len(ch), "cap:", cap(ch))
	for i := 0; i < 4; i++ {
		v, ok := <-ch
		fmt.Println(i, v, ok)
	}
}

func caseC() {
	ch := make(chan int, 2)
	ch <- 1
	close(ch)

	for v := range ch {
		fmt.Println("range:", v)
	}
	fmt.Println("range done")
}

func caseD() {
	var ch chan int
	close(ch)
}

func caseE() {
	ch := make(chan int, 1)
	close(ch)
	ch <- 42
}

func caseF() {
	ch := make(chan int)
	go func() {
		time.Sleep(20 * time.Millisecond)
		close(ch)
	}()

	var nilCh chan int
	for i := 0; i < 3; i++ {
		select {
		case v, ok := <-ch:
			fmt.Println("ch:", v, ok)
		case v := <-nilCh:
			fmt.Println("nilCh:", v)
		}
	}
}

func main() {
	fmt.Println("=== caseA ===")
	caseA()
	fmt.Println("=== caseB ===")
	caseB()
	fmt.Println("=== caseC ===")
	caseC()
	fmt.Println("=== caseF ===")
	caseF()
}
