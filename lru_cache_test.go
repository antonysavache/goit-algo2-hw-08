package main

import "testing"

func TestLRUCacheMissThenHit(t *testing.T) {
	cache := NewLRUCache(2)
	key := RangeKey{Left: 0, Right: 9}

	if got := cache.Get(key); got != -1 {
		t.Fatalf("expected cache miss (-1), got %d", got)
	}

	cache.Put(key, 42)
	if got := cache.Get(key); got != 42 {
		t.Fatalf("expected cache hit with 42, got %d", got)
	}
}

func TestLRUCacheEvictsLeastRecentlyUsed(t *testing.T) {
	cache := NewLRUCache(2)
	a := RangeKey{Left: 0, Right: 1}
	b := RangeKey{Left: 2, Right: 3}
	c := RangeKey{Left: 4, Right: 5}

	cache.Put(a, 1)
	cache.Put(b, 2)
	cache.Get(a) // touch a, making b the least-recently-used
	cache.Put(c, 3)

	if got := cache.Get(b); got != -1 {
		t.Fatalf("expected b to be evicted, got %d", got)
	}
	if got := cache.Get(a); got != 1 {
		t.Fatalf("expected a to survive, got %d", got)
	}
	if got := cache.Get(c); got != 3 {
		t.Fatalf("expected c to survive, got %d", got)
	}
}

func TestLRUCacheRemove(t *testing.T) {
	cache := NewLRUCache(2)
	key := RangeKey{Left: 0, Right: 1}
	cache.Put(key, 10)
	cache.Remove(key)

	if got := cache.Get(key); got != -1 {
		t.Fatalf("expected key to be removed, got %d", got)
	}
	if cache.Len() != 0 {
		t.Fatalf("expected empty cache, got len %d", cache.Len())
	}
}
