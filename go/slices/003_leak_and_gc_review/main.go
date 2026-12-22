package main

import (
	"bytes"
	"fmt"
)

type Event struct {
	ID      string
	Payload []byte
}

type EventBuffer struct {
	items []*Event
}

func (b *EventBuffer) Push(e *Event) {
	b.items = append(b.items, e) // Здесь будет несколько переаллокаций памяти, потому что начальный размер items == 0
}

func (b *EventBuffer) KeepFirst(n int) {
	if n < len(b.items) {
		b.items = b.items[:n] // Аналогично используется начальный массив. Здесь меняется длина, базовый массив остается тот же. GC не соберет данные
	}
}

func (b *EventBuffer) Window(start, end int) []*Event {
	if start < 0 || end > len(b.items) || start > end {
		return nil
	}
	return b.items[start:end] // Опять работаем с базовым массивом. Если изменим значение или используем append первоначальные данные могут перезаписаться
}

type TraceRegistry struct {
	traces map[string][]byte
}

func NewTraceRegistry() *TraceRegistry {
	return &TraceRegistry{traces: make(map[string][]byte)}
}

func (r *TraceRegistry) Register(key string, rawBody []byte) {
	prefix := []byte("trace_id=")
	idx := bytes.Index(rawBody, prefix)
	if idx == -1 {
		return
	}
	start := idx + len(prefix)
	rest := rawBody[start:]
	end := bytes.IndexByte(rest, '\n')
	if end == -1 {
		end = len(rest)
	}
	r.traces[key] = rest[:end] // мы передаем тот же базовый массив.
	// Если кто-то поменяет значение, то поменяется и тут. Лучше склонировать
	// Также GC не очистит весь массив у rawBody, потому что мы ссылаемся на базовый массив в r.traces
}

func FilterActive(src []int, keep func(int) bool) []int {
	res := src[:0] // len = 0, cap=5 сохраняется тот же массив первоначальный, поменял бы на make([]int, 0, len(src))
	for _, v := range src {
		if keep(v) {
			res = append(res, v) // перезаписываем первоначальный
		}
	}
	return res
}

/*
 * Найденные проблемы:
 * 1. make(map[string][]byte) без начального размера
 * 2. EventBuffer.items без начального размера
 * 1 и 2 пункты поведут за собой аллокацию данных
 */

func main() {
	reg := NewTraceRegistry()
	raw := append([]byte("trace_id=abc-123\n"), make([]byte, 1<<20)...) // len=17 + 1 << 20 cap = 8192 + 1 << 20 // Для крупных объектов (> 32 КиБ) выделение идёт кратно размеру страницы рантайма — 8 КиБ (8192 байта).
	reg.Register("req-1", raw)                                          // хоть сюда и передается переменная по значению, сам массив с данными передается по ссылке

	buf := &EventBuffer{}
	for i := range 10 {
		buf.Push(&Event{
			ID:      fmt.Sprintf("ev-%d", i),
			Payload: make([]byte, 1024),
		})
	}
	win := buf.Window(0, 3)
	buf.KeepFirst(2)

	nums := []int{1, 2, 3, 4, 5}
	filtered := FilterActive(nums, func(v int) bool { return v%2 == 0 })

	fmt.Println(string(reg.traces["req-1"]), len(win), len(buf.items), filtered, nums)
}
