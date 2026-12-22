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
