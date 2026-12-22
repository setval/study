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
	// [REVIEW] 1) Нет проверки n < 0 — вызов KeepFirst(-1) вызовет панику.
	// 2) Реслайсинг b.items[:n] уменьшает только len, но не зануляет указатели *Event
	// в хвосте [n:len(b.items)]. GC не сможет собрать отброшенные Event и их Payload,
	// пока жив backing array. Исправление: clear(b.items[n:]) перед b.items = b.items[:n].
	if n < len(b.items) {
		b.items = b.items[:n]
	}
}

func (b *EventBuffer) Window(start, end int) []*Event {
	if start < 0 || end > len(b.items) || start > end {
		return nil
	}
	// [REVIEW] Неизолированный подслайс: делит backing array с b.items и сохраняет
	// cap(b.items)-start. Последствия: 1) append(win, ...) перезапишет элементы в b.items;
	// 2) пока win жив, он удерживает весь backing array (и все *Event);
	// 3) после KeepFirst(2) win в main() пересекается с отброшенным хвостом (а с clear станет nil).
	// Исправление: slices.Clone(b.items[start:end]) для изоляции (или b.items[start:end:end] для защиты только от append).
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
	// [REVIEW] В Go []byte не может быть const — только package-level var (или const string).
	// если данных много возможно поиск по префиксу долгая задача.
	// Возможно быстрее было бы сначала разбить все по \n, далее =, а потом уже среди них искать по ключу trace. Не уверен, надо проверить
	// Либо на уровне веб-фреймворка сразу разбивать, а тут уже получать за o(1) времени, потому что в будущем помимо trace_id может понадобиться другое поле
	// [REVIEW] bytes.Index не аллоцирует память и оптимизирован в stdlib; bytes.Split по \n и = выделил бы лишние слайсы и был бы медленнее.
	// Но сама идея искать только подстроку "trace_id=" неточна по формату: сработает и на "foo_trace_id=".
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
	// [REVIEW] Критичная утечка памяти и отсутствие изоляции: rest[:end] ссылается на backing array
	// всего rawBody (в примере >1 MiB). Пока ключ живёт в мапе r.traces, GC не может освободить весь буфер.
	// Плюс мутация/переиспользование rawBody вызывающим кодом перезапишет значение в мапе.
	// Исправление: скопировать срез — bytes.Clone(rest[:end]) (или хранить string(rest[:end]) в map[string]string).
	r.traces[key] = rest[:end]
}

func FilterActive(src []int, keep func(int) bool) []int {
	// [REVIEW] Скрытая мутация входного слайса: res := src[:0] переиспользует backing array src,
	// поэтому append перезаписывает исходный nums (в выводе nums становится [2 4 3 4 5]).
	// Для типов с указателями при in-place фильтрации также потребуется clear хвоста src[len(res):].
	// Исправление: если функция не должна менять вход — создавать новый слайс (var res []int).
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
	// [REVIEW] Это имитация тела запроса. len("trace_id=abc-123\n") == 17, так что итоговый len равен 17 + 1<<20 (а не 1 + 1<<20), cap определяется правилами роста слайса в append.
	reg.Register("req-1", raw) // хоть сюда и передается переменная по значению, сам массив с данными передается по ссылке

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
