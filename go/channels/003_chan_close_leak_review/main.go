package main

import (
	"fmt"
	"sync"
	"time"
)

func fanIn(sources []<-chan string) <-chan string {
	out := make(chan string)

	for _, src := range sources {
		go func(ch <-chan string) {
			for msg := range ch {
				out <- msg
			}
			close(out)
		}(src)
	}

	return out
}

func fetchFirst(replicas []func() string) string {
	res := make(chan string)

	for _, r := range replicas {
		go func(fn func() string) {
			res <- fn()
		}(r)
	}

	return <-res
}

func mergeWithTimeout(a, b <-chan int, timeout time.Duration) (sum, count int) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	for {
		select {
		case v, ok := <-a:
			if ok {
				sum += v
				count++
			}
		case v, ok := <-b:
			if ok {
				sum += v
				count++
			}
		case <-timer.C:
			return sum, count
		}
	}
}

func main() {
	var wg sync.WaitGroup
	a := make(chan int, 2)
	b := make(chan int, 2)
	a <- 1
	a <- 2
	b <- 3
	close(a)
	close(b)

	wg.Add(1)
	go func() {
		defer wg.Done()
		s, c := mergeWithTimeout(a, b, 50*time.Millisecond)
		fmt.Println("merge:", s, c)
	}()
	wg.Wait()
}
