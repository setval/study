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
	b.items = append(b.items, e) // // Здесь будет несколько переаллокаций памяти, потому что начальный размер items == 0
}

func (b *EventBuffer) KeepFirst(n int) {
	// [REVIEW] Суть найдена верно. Дополнить:
	// 1) GC удерживает данные именно потому, что элементы — указатели (*Event), оставшиеся не-nil в хвосте [n:len(b.items)].
	// 2) Исправление: clear(b.items[n:]) перед b.items = b.items[:n].
	// 3) Edge case: нет проверки n < 0 — KeepFirst(-1) вызовет панику.
	if n < len(b.items) {
		b.items = b.items[:n] // Аналогично используется начальный массив. Здесь меняется длина, базовый массив остается тот же. GC не соберет данные
	}
}

func (b *EventBuffer) Window(start, end int) []*Event {
	if start < 0 || end > len(b.items) || start > end {
		return nil
	}
	// [REVIEW] Суть найдена верно. Дополнить:
	// 1) Пока win жив, он также удерживает весь backing array b.items (и все *Event).
	// 2) Обратный эффект: после KeepFirst(2) win в main() всё ещё ссылается на отброшенный элемент (а с clear станет nil).
	// 3) Исправление: slices.Clone(b.items[start:end]) для полной изоляции (или b.items[start:end:end], если нужно запретить только append).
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
	//Если кто-то поменяет значение, то поменяется и тут. Лучше склонировать
	// Также GC не очистит весь массив у rawBody, потому что мы ссылаемся на базовый массив в r.traces
	// [REVIEW] Отлично, все 3 аспекта найдены точно.
	// Идиоматично: bytes.Clone(rest[:end]) (Go 1.20+) или хранить string(rest[:end]) в map[string]string (экономит 8 байт на заголовок и гарантирует иммутабельность).
	// Доп. edge case: bytes.Index сработает и на подстроке внутри другого ключа (например, foo_trace_id=).
}

func FilterActive(src []int, keep func(int) bool) []int {
	res := src[:0] // len = 0, cap=5 сохраняется тот же массив первоначальный, поменял бы на make([]int, 0, len(src))
	// [REVIEW] Верно. Нюанс: make([]int, 0, len(src)) убирает переаллокации, но при низкой селективности переаллоцирует до len(src) (vs var res []int).
	// Если же нужна именно in-place фильтрация, для типов с указателями понадобится clear(src[len(res):]).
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
