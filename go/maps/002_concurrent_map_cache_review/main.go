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
		delete(c.data, k)
	}
}

type FeatureFlags struct {
	mu    sync.RWMutex
	flags map[string]bool
}

func NewFeatureFlags(initial map[string]bool) *FeatureFlags {
	return &FeatureFlags{
		flags: initial,
	}
}

func (f *FeatureFlags) Enabled(name string) bool {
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
