package main

import (
	"errors"
	"fmt"
	"sync"
)

var ErrNotFound = errors.New("not found")

type TempError struct {
	Code int
	Msg  string
}

func (e *TempError) Error() string {
	return fmt.Sprintf("temp(%d): %s", e.Code, e.Msg)
}

func recoverHelper() any {
	return recover()
}

func runJob(fn func()) {
	defer func() {
		if r := recoverHelper(); r != nil {
			fmt.Println("recovered:", r)
		}
	}()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		fn()
	}()
	wg.Wait()
}

func fetchUser(id int) error {
	if id == 0 {
		return fmt.Errorf("fetch user %d: %v", id, ErrNotFound)
	}
	return fmt.Errorf("upstream failed: %v", &TempError{Code: 503, Msg: "busy"})
}

func handleErrors(id int) {
	err := fetchUser(id)
	if err == ErrNotFound {
		fmt.Println("user missing")
		return
	}
	if te, ok := err.(*TempError); ok {
		fmt.Println("retryable code:", te.Code)
		return
	}
	fmt.Println("unknown error:", err)
}

func main() {
	handleErrors(0)
	handleErrors(1)

	runJob(func() {
		panic("unexpected failure")
	})
	fmt.Println("service still alive")
}
