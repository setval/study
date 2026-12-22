package main

import (
	"fmt"
	"runtime/debug"
)

type IndexEntry struct {
	ID       *int64
	Shard    *uint16
	Active   *bool
	Metadata map[string]*string
}

type Index struct {
	byKey map[string]*IndexEntry
}

func NewIndex(n int) *Index {
	return &Index{
		byKey: make(map[string]*IndexEntry, n),
	}
}

func (idx *Index) Put(key string, id int64, shard uint16, active bool) {
	idCopy := id
	shardCopy := shard
	activeCopy := active
	idx.byKey[key] = &IndexEntry{
		ID:       &idCopy,
		Shard:    &shardCopy,
		Active:   &activeCopy,
		Metadata: map[string]*string{},
	}
}

func BuildSummary(idx *Index) *string {
	msg := fmt.Sprintf("entries=%d", len(idx.byKey))
	return &msg
}

func configureRuntime() {
	debug.SetGCPercent(800)
	debug.SetMemoryLimit(2 * 1024 * 1024 * 1024)
}

func main() {
	configureRuntime()

	idx := NewIndex(100)
	for i := 0; i < 100; i++ {
		idx.Put(fmt.Sprintf("k:%d", i), int64(i), uint16(i%4), i%2 == 0)
	}

	s := BuildSummary(idx)
	fmt.Println(*s)
}
