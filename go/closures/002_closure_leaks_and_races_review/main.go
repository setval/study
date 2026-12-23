package main

import (
	"fmt"
	"sync"
)

type RawReport struct {
	ID      string
	Payload []byte
}

func (r *RawReport) Summary() string {
	return fmt.Sprintf("report:%s bytes=%d", r.ID, len(r.Payload))
}

type Handler func() string

type ReportRegistry struct {
	mu       sync.Mutex
	handlers []Handler
}

func (reg *ReportRegistry) RegisterFromRaw(raw *RawReport) {
	id := raw.ID
	size := len(raw.Payload)

	reg.mu.Lock()
	defer reg.mu.Unlock()

	reg.handlers = append(reg.handlers, func() string {
		if raw == nil {
			return ""
		}
		return fmt.Sprintf("id=%s size=%d", id, size)
	})
}

func (reg *ReportRegistry) RegisterSummary(raw *RawReport) {
	reg.mu.Lock()
	defer reg.mu.Unlock()

	reg.handlers = append(reg.handlers, raw.Summary)
}

func (reg *ReportRegistry) RunBatch(items []string) []string {
	var wg sync.WaitGroup
	results := make([]string, len(items))
	var lastErr error

	for idx, item := range items {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if item == "" {
				lastErr = fmt.Errorf("empty item at %d", idx)
				return
			}
			results[idx] = "ok:" + item
		}()
	}

	wg.Wait()
	if lastErr != nil {
		fmt.Println("batch error:", lastErr)
	}
	return results
}

func (reg *ReportRegistry) CountMatching(values []int, threshold int) int {
	count := 0
	for _, v := range values {
		check := func(x int) bool {
			return x > threshold
		}
		if check(v) {
			count++
		}
	}
	return count
}

func (reg *ReportRegistry) HasHandler(h Handler) bool {
	reg.mu.Lock()
	defer reg.mu.Unlock()

	for _, existing := range reg.handlers {
		if existing != nil && h != nil && fmt.Sprintf("%p", existing) == fmt.Sprintf("%p", h) {
			return true
		}
	}
	return false
}

func main() {
	reg := &ReportRegistry{}
	big := &RawReport{
		ID:      "r1",
		Payload: make([]byte, 32<<20),
	}
	reg.RegisterFromRaw(big)
	reg.RegisterSummary(big)

	res := reg.RunBatch([]string{"a", "", "c"})
	fmt.Println("batch:", res)
	fmt.Println("matching:", reg.CountMatching([]int{1, 5, 10, 2}, 4))
	fmt.Println("handlers:", len(reg.handlers))
}
