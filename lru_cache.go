package main

import "container/list"

// RangeKey identifies a cached Range(left, right) query.
type RangeKey struct {
	Left, Right int
}

type lruEntry struct {
	key   RangeKey
	value int64
}

// LRUCache is a fixed-capacity least-recently-used cache keyed by RangeKey.
type LRUCache struct {
	capacity int
	order    *list.List
	items    map[RangeKey]*list.Element
}

func NewLRUCache(capacity int) *LRUCache {
	return &LRUCache{
		capacity: capacity,
		order:    list.New(),
		items:    make(map[RangeKey]*list.Element, capacity),
	}
}

// Get returns the cached value, or -1 on a cache miss.
func (c *LRUCache) Get(key RangeKey) int64 {
	el, ok := c.items[key]
	if !ok {
		return -1
	}
	c.order.MoveToFront(el)
	return el.Value.(*lruEntry).value
}

func (c *LRUCache) Put(key RangeKey, value int64) {
	if el, ok := c.items[key]; ok {
		el.Value.(*lruEntry).value = value
		c.order.MoveToFront(el)
		return
	}

	el := c.order.PushFront(&lruEntry{key: key, value: value})
	c.items[key] = el

	if c.order.Len() > c.capacity {
		oldest := c.order.Back()
		if oldest != nil {
			c.order.Remove(oldest)
			delete(c.items, oldest.Value.(*lruEntry).key)
		}
	}
}

// Remove evicts a single key, if present.
func (c *LRUCache) Remove(key RangeKey) {
	if el, ok := c.items[key]; ok {
		c.order.Remove(el)
		delete(c.items, key)
	}
}

// Keys returns all cached keys in no particular order, for invalidation scans.
func (c *LRUCache) Keys() []RangeKey {
	keys := make([]RangeKey, 0, len(c.items))
	for key := range c.items {
		keys = append(keys, key)
	}
	return keys
}

func (c *LRUCache) Len() int {
	return c.order.Len()
}
