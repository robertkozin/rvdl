package main

import (
	"sync"
	"sync/atomic"
	"time"
)

type coalesceItem struct {
	ready     atomic.Bool
	mu        sync.Mutex
	t         time.Time
	permalink string
	filename  string
	mime      string
	err       error
}

type mediaItem struct {
	t         time.Time
	permalink string
	kind      string
	id        string
	url       string
	url2      string
	filename  string
	ext       string
	mime      string
}

var (
	coalesceMap = map[string]*coalesceItem{}
	coalesceMu  sync.Mutex
)

func coalesceLookup(kind, id string) *coalesceItem {
	// fast read
	key := kind + id
	if item, ok := coalesceMap[key]; ok {
		return item
	}

	// slow read-write
	coalesceMu.Lock()
	defer coalesceMu.Unlock()
	if item, ok := coalesceMap[key]; ok {
		return item
	}
	item := new(coalesceItem)
	coalesceMap[key] = item
	return item
}

func coalesceDo(item *coalesceItem) {
	if item.ready.Load() {

	}

	item.mu.Lock()
	defer item.mu.Unlock()
	defer item.ready.Store(true)
	/// TODO
}
