package main

import (
	"fmt"
	"sync"
)

type waiter[T any] struct {
	elem  T
	ok    bool
	ready chan struct{}
}

type Chan[T any] struct {
	mu     sync.Mutex
	buf    []T
	qcount int
	sendx  int
	recvx  int
	closed bool
	sendq  []*waiter[T]
	recvq  []*waiter[T]
}

func NewChan[T any](capacity int) *Chan[T] {
	// TODO: реализовать конструктор
	return nil
}

func (c *Chan[T]) Send(v T) {
	// TODO: реализовать отправку (nil, closed, direct handoff, буфер, sendq)
}

func (c *Chan[T]) Recv() (T, bool) {
	// TODO: реализовать чтение (nil, буфер + пробуждение sendq, direct handoff, closed, recvq)
	var zero T
	return zero, false
}

func (c *Chan[T]) Close() {
	// TODO: реализовать закрытие и пробуждение всех ожидающих из recvq и sendq
}

func (c *Chan[T]) Len() int {
	// TODO: реализовать
	return 0
}

func (c *Chan[T]) Cap() int {
	// TODO: реализовать
	return 0
}

func main() {
	fmt.Println("implement Chan[T] and add self-checks here")
}
