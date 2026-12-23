package main

import (
	"context"
	"fmt"
)

func Memoize[K comparable, V any](fn func(ctx context.Context, key K) (V, error)) func(ctx context.Context, key K) (V, error) {
	// TODO: implement
	return nil
}

func main() {
	fmt.Println("implement Memoize in main.go")
}
