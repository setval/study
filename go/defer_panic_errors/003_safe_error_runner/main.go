package main

import (
	"errors"
	"fmt"
)

var ErrTaskPanicked = errors.New("task panicked")

type PanicError struct {
	Task  string
	Value any
	Stack []byte
}

func (e *PanicError) Error() string {
	// TODO: верните информативное сообщение
	return ""
}

func (e *PanicError) Unwrap() error {
	// TODO: свяжите PanicError с ErrTaskPanicked
	return nil
}

func RunAll(tasks map[string]func() error) error {
	// TODO: запустите задачи параллельно, перехватывая паники внутри каждой горутины,
	// оберните ошибки с именем задачи и объедините через errors.Join
	return nil
}

func main() {
	errBadInput := errors.New("bad input")

	err := RunAll(map[string]func() error{
		"ok": func() error {
			return nil
		},
		"fail": func() error {
			return errBadInput
		},
		"boom": func() error {
			panic("boom")
		},
	})

	fmt.Println("combined:", err)
	fmt.Println("is bad input:", errors.Is(err, errBadInput))
	fmt.Println("is panicked:", errors.Is(err, ErrTaskPanicked))

	var pe *PanicError
	if errors.As(err, &pe) {
		fmt.Println("panic task:", pe.Task, "value:", pe.Value)
	}
}
