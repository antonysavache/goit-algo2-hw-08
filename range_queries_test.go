package main

import (
	"math/rand"
	"testing"
)

func TestRangeSumNoCache(t *testing.T) {
	array := []int64{1, 2, 3, 4, 5}
	if got := RangeSumNoCache(array, 1, 3); got != 9 {
		t.Fatalf("expected 9, got %d", got)
	}
}

func TestUpdateNoCache(t *testing.T) {
	array := []int64{1, 2, 3}
	UpdateNoCache(array, 1, 100)
	if array[1] != 100 {
		t.Fatalf("expected array[1] == 100, got %d", array[1])
	}
}

func TestRangeSumWithCacheHitsAfterFirstCall(t *testing.T) {
	array := []int64{1, 2, 3, 4, 5}
	cache := NewLRUCache(10)

	first := RangeSumWithCache(cache, array, 0, 4)
	if first != 15 {
		t.Fatalf("expected 15, got %d", first)
	}

	key := RangeKey{Left: 0, Right: 4}
	if cached := cache.Get(key); cached != 15 {
		t.Fatalf("expected value to be cached as 15, got %d", cached)
	}
}

func TestUpdateWithCacheInvalidatesOverlappingRanges(t *testing.T) {
	array := []int64{1, 2, 3, 4, 5}
	cache := NewLRUCache(10)

	RangeSumWithCache(cache, array, 0, 2) // covers index 1
	RangeSumWithCache(cache, array, 3, 4) // does not cover index 1

	UpdateWithCache(cache, array, 1, 100)

	if got := cache.Get(RangeKey{Left: 0, Right: 2}); got != -1 {
		t.Fatalf("expected overlapping range to be invalidated, got %d", got)
	}
	if got := cache.Get(RangeKey{Left: 3, Right: 4}); got != 9 {
		t.Fatalf("expected non-overlapping range to remain cached as 9, got %d", got)
	}

	// Recomputing the invalidated range must reflect the update.
	if got := RangeSumWithCache(cache, array, 0, 2); got != 104 {
		t.Fatalf("expected updated sum 104, got %d", got)
	}
}

func TestMakeQueriesProducesRequestedCount(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	queries := MakeQueries(rng, 1000, 500, 30, 0.95, 0.03)

	if len(queries) != 500 {
		t.Fatalf("expected 500 queries, got %d", len(queries))
	}
	for _, query := range queries {
		if query.Kind == QueryRange && (query.A < 0 || query.B >= 1000 || query.A > query.B) {
			t.Fatalf("invalid range query: %+v", query)
		}
		if query.Kind == QueryUpdate && (query.A < 0 || query.A >= 1000) {
			t.Fatalf("invalid update query: %+v", query)
		}
	}
}
