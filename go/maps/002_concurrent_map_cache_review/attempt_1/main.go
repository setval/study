package main

import (
	"fmt"
	"sync"
	"time"
)

type ProfileCache struct {
	data map[string][]byte
}

func NewProfileCache() *ProfileCache {
	return &ProfileCache{
		data: make(map[string][]byte, 100_000),
	}
}

// В get и set у нас может быт гонка данных. recover никак не поможет. Вот перехватит он эту панику, а кэш невалидный все равно останется
// Нам нужно это обернуть в мьютексы, либо использовать sync.Map
// Возьму sync.Map, если мы много будем читать. У нас много ключей уникальный.
// По условию несколько обработчиков используют ими параллельно.
// При sync.RWMutex блокируется вся мапа, а с sync.Map только внутренний узел дерева у этой map
// С sync.Map я могу получить промах по кэшу, но sync.RWMutex может стать узким горлышком,
// если у нас много горутин - горлышком будет кэш-линия, куда нужно записать счетчик слушателей и писателей разным ядрами процессора
// Опять же, если горутин 3-4, то разницы не заметим.
// [REVIEW] Во-первых, recover() не перехватывает конкурентный доступ к map: рантайм вызывает не panic, а fatal error (internal/runtime/maps.fatal / runtime.throw), который мгновенно завершает процесс.
// [REVIEW] Во-вторых, для ProfileCache (много записей новых уникальных ключей 50/50 с чтением) лучше подходит map + sync.RWMutex (или шардированный кэш), а не sync.Map — последний выигрывает на read-mostly или disjoint-keys нагрузках.
// [REVIEW] Также в этом ревью не упомянута гонка с EvictAll() и алиасинг []byte (Set/Get передают срез по ссылке без копирования).
func (c *ProfileCache) Set(key string, val []byte) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recovered from map write error:", r)
		}
	}()
	c.data[key] = val
}

func (c *ProfileCache) Get(key string) ([]byte, bool) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recovered from map read error:", r)
		}
	}()
	v, ok := c.data[key]
	return v, ok
}

func (c *ProfileCache) EvictAll() {
	for k := range c.data {
		// функция delete помечает слайсы удаленными, но память в ней останется до следующего обхода gc
		// но тут и это не поможет. у нас сохраняется слайс байтов. gc может думать мы данные еще используем
		// если хотим прям очистить как надо - заново проинициалиировать с тем же объемом памяти make(map[string][]byte, 100_000)
		// у sync.Map функция Clear это делает
		// [REVIEW] Неточно: delete зануляет слот (включая заголовок []byte), поэтому GC соберёт сами байты (если нет внешних ссылок). Удерживается память именно самой хеш-таблицы (бакетов/таблиц), которая не сжимается после delete.
		// [REVIEW] Пересоздание с тем же capacity 100_000 снова сразу зарезервирует большой объём памяти; если цель — отдать память после пика, лучше make(map[string][]byte) (или переиспользовать через clear(c.data), если объём нужен).
		// [REVIEW] Также сам EvictAll() работает с c.data без блокировки — это отдельная гонка данных с Set/Get.
		delete(c.data, k)
	}
}

type FeatureFlags struct {
	mu    sync.RWMutex
	flags map[string]bool
}

func NewFeatureFlags(initial map[string]bool) *FeatureFlags {
	// [REVIEW] Не найдено: ссылка на initial сохраняется напрямую без копирования (maps.Clone(initial)). Любая запись в initial снаружи после создания FeatureFlags вызовет гонку данных и fatal error в обход мьютекса.
	return &FeatureFlags{
		flags: initial,
	}
}

func (f *FeatureFlags) Enabled(name string) bool {
	// [REVIEW] Не найдено: для почти неизменяемых флагов, читаемых на каждом запросе, sync.RWMutex создаёт contention на кэш-линии readerCount (вы сами верно это отметили выше). Здесь лучше sync.Map или atomic.Pointer[map[string]bool] с copy-on-write при редкой записи.
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.flags[name]
}

func (f *FeatureFlags) SetOnce(name string, val bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.flags[name]; !exists {
		f.flags[name] = val
	}
}

func main() {
	cache := NewProfileCache()
	var wg sync.WaitGroup

	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				key := fmt.Sprintf("user:%d:%d", id, j) // user:1:500
				cache.Set(key, make([]byte, 1024))
				_, _ = cache.Get(key)
			}
		}(i)
	}

	time.Sleep(time.Millisecond) // нет гарантий, что в кэш будет записано через миллисекунду. Даже если запишут какой-то другой эндпоинт может вызвать кэш
	cache.EvictAll()
	wg.Wait()

	ff := NewFeatureFlags(map[string]bool{"new_ui": true})
	fmt.Println("new_ui:", ff.Enabled("new_ui"))
}
