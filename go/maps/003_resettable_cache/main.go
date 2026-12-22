package main

import "fmt"

type MutableCache[K comparable, V any] struct {
	// TODO: определите поля
}

func NewMutableCache[K comparable, V any](initialCap int) *MutableCache[K, V] {
	// TODO: реализуйте конструктор
	return &MutableCache[K, V]{}
}

func (c *MutableCache[K, V]) Get(key K) (V, bool) {
	// TODO: реализуйте чтение
	var zero V
	return zero, false
}

func (c *MutableCache[K, V]) Set(key K, val V) {
	// TODO: реализуйте запись и отслеживание peak
}

func (c *MutableCache[K, V]) Delete(key K) {
	// TODO: реализуйте удаление
}

func (c *MutableCache[K, V]) Len() int {
	// TODO: верните текущее число элементов
	return 0
}

func (c *MutableCache[K, V]) Reset() {
	// TODO: очистите кэш так, чтобы память вернулась рантайму/GC
}

func (c *MutableCache[K, V]) ShrinkIfSparse(minCap int) {
	// TODO: пересоздайте внутреннюю map, если она сильно разрежена
}

type ReadMostlyCache[K comparable, V any] struct {
	// TODO: выберите подходящий примитив синхронизации
}

func NewReadMostlyCache[K comparable, V any]() *ReadMostlyCache[K, V] {
	// TODO: реализуйте конструктор
	return &ReadMostlyCache[K, V]{}
}

func (c *ReadMostlyCache[K, V]) Get(key K) (V, bool) {
	// TODO: реализуйте чтение
	var zero V
	return zero, false
}

func (c *ReadMostlyCache[K, V]) LoadOrStore(key K, val V) (actual V, loaded bool) {
	// TODO: реализуйте атомарное получение или запись
	return val, false
}

func (c *ReadMostlyCache[K, V]) Reset() {
	// TODO: безопасно сбросьте кэш
}

func main() {
	mc := NewMutableCache[string, int](16)
	mc.Set("a", 1)
	mc.Set("b", 2)
	fmt.Println("mutable len:", mc.Len())

	rc := NewReadMostlyCache[string, string]()
	val, loaded := rc.LoadOrStore("env", "prod")
	fmt.Println("read-mostly:", val, loaded)
}
