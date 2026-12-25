package macos

import (
	"container/list"
	"sync"
)

// lruCache is a small bounded, concurrency-safe least-recently-used cache for
// uintptr CoreFoundation/CoreText handles. Unlike a full-clear cache, evicting
// removes only the single least-recently-used entry so a working set larger than
// a small threshold cannot collapse cache hit rate to zero.
type lruCache[K comparable] struct {
	mu    sync.Mutex
	cap   int
	items map[K]*list.Element
	order *list.List // front = most recently used, back = least recently used
}

type lruEntry[K comparable] struct {
	key K
	val uintptr
}

func newLRUCache[K comparable](capacity int) *lruCache[K] {
	if capacity < 1 {
		panic("lruCache: capacity must be positive")
	}
	return &lruCache[K]{
		cap:   capacity,
		items: make(map[K]*list.Element, capacity),
		order: list.New(),
	}
}

func (c *lruCache[K]) get(key K) (uintptr, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	elem, ok := c.items[key]
	if !ok {
		return 0, false
	}
	c.order.MoveToFront(elem)
	return elem.Value.(lruEntry[K]).val, true
}

func (c *lruCache[K]) len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}

// getOrAdd returns the cached handle for key, invoking build outside the lock on
// a miss. When the cache is full it evicts and releases (via onEvict, outside the
// lock) only the least-recently-used handle. Concurrent builders for the same key
// converge on one cached handle and release the unused extras.
func (c *lruCache[K]) getOrAdd(key K, build func() uintptr, onEvict func(uintptr)) uintptr {
	if v, ok := c.get(key); ok {
		return v
	}
	v := build()
	if v == 0 {
		return 0
	}

	c.mu.Lock()
	if elem, ok := c.items[key]; ok {
		// Another goroutine finished building the same key first; use theirs.
		c.order.MoveToFront(elem)
		existing := elem.Value.(lruEntry[K]).val
		c.mu.Unlock()
		onEvict(v) // release our unused duplicate outside lock
		return existing
	}
	var evicted uintptr
	if len(c.items) >= c.cap {
		oldest := c.order.Back()
		if oldest != nil {
			ent := oldest.Value.(lruEntry[K])
			delete(c.items, ent.key)
			c.order.Remove(oldest)
			evicted = ent.val
		}
	}
	c.items[key] = c.order.PushFront(lruEntry[K]{key: key, val: v})
	c.mu.Unlock()

	if evicted != 0 {
		onEvict(evicted)
	}
	return v
}

// reset releases every cached handle via onEvict outside the lock and empties
// the cache. Used by tests to verify zero leaks and double-releases.
func (c *lruCache[K]) reset(onEvict func(uintptr)) {
	c.mu.Lock()
	var handles []uintptr
	for _, elem := range c.items {
		handles = append(handles, elem.Value.(lruEntry[K]).val)
	}
	clear(c.items)
	c.order.Init()
	c.mu.Unlock()

	for _, h := range handles {
		if h != 0 {
			onEvict(h)
		}
	}
}
