package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
)

func caseRunNext() {
	runtime.GOMAXPROCS(1)
	var wg sync.WaitGroup
	wg.Add(5)

	for i := 0; i < 5; i++ {
		go func(id int) {
			defer wg.Done()
			fmt.Print(id, " ")
		}(i)
	}

	wg.Wait()
	fmt.Println()
}

func caseGosched() {
	runtime.GOMAXPROCS(1)
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 0; i < 3; i++ {
			fmt.Print("A", i, " ")
			runtime.Gosched()
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < 3; i++ {
			fmt.Print("B", i, " ")
			runtime.Gosched()
		}
	}()

	wg.Wait()
	fmt.Println()
}

func casePreemption() {
	runtime.GOMAXPROCS(1)
	var stop atomic.Bool
	done := make(chan struct{})

	go func() {
		x := 0
		for !stop.Load() {
			x++
		}
		fmt.Println("worker stopped:", x > 0)
		close(done)
	}()

	runtime.Gosched()
	stop.Store(true)
	<-done
}

func main() {
	fmt.Println("=== caseRunNext ===")
	caseRunNext()
	fmt.Println("=== caseGosched ===")
	caseGosched()
	fmt.Println("=== casePreemption ===")
	casePreemption()
}
