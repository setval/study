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
	b.items = append(b.items, e)
}

func (b *EventBuffer) KeepFirst(n int) {
	if n < len(b.items) {
		b.items = b.items[:n]
	}
}

func (b *EventBuffer) Window(start, end int) []*Event {
	if start < 0 || end > len(b.items) || start > end {
		return nil
	}
	return b.items[start:end]
}

type TraceRegistry struct {
	traces map[string][]byte
}

func NewTraceRegistry() *TraceRegistry {
	return &TraceRegistry{traces: make(map[string][]byte)}
}

func (r *TraceRegistry) Register(key string, rawBody []byte) {
	prefix := []byte("trace_id=") // ключ вынести в константы
	// если данных много возможно поиск по префиксу долгая задача.
	// Возможно быстрее было бы сначала разбить все по \n, далее =, а потом уже среди них искать по ключу trace. Не уверен, надо проверить
	// Либо на уровне веб-фреймворка сразу разбивать, а тут уже получать за o(1) времени, потому что в будущем помимо trace_id может понадобиться другое поле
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
	r.traces[key] = rest[:end]
}

func FilterActive(src []int, keep func(int) bool) []int {
	res := src[:0]
	for _, v := range src {
		if keep(v) {
			res = append(res, v)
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
	raw := append([]byte("trace_id=abc-123\n"), make([]byte, 1<<20)...) // здесь создадится с len и cap 1<<20 + 1 - оптимизация языка. Или это возможно иммитация настоящего запроса
	reg.Register("req-1", raw)                                          // хоть сюда и передается переменная по значению, сам массив с данными передается по ссылке

	buf := &EventBuffer{}
	for i := range 10 {
		buf.Push(&Event{
			ID:      fmt.Sprintf("ev-%d", i),
			Payload: make([]byte, 1024), // в коде мы нигде сейчас не применяем это поле. Отсюда заранее выделять память нет смысла
			// И вроде если использовать так, то из-за большого размера данные массива будут лежать в куче, а не в стеке. Что у payload, что у make([]byte, 1<<20)...
			// // И нужно будет время для GC для чистки после завершения работы
		})
	}
	win := buf.Window(0, 3)
	buf.KeepFirst(2)

	nums := []int{1, 2, 3, 4, 5}
	filtered := FilterActive(nums, func(v int) bool { return v%2 == 0 })

	fmt.Println(string(reg.traces["req-1"]), len(win), len(buf.items), filtered, nums)
}
