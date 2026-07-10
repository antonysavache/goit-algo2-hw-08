package main

import "math/rand"

// RangeSumNoCache computes the sum of array[left:right+1] directly.
func RangeSumNoCache(array []int64, left, right int) int64 {
	var sum int64
	for i := left; i <= right; i++ {
		sum += array[i]
	}
	return sum
}

// UpdateNoCache assigns array[index] = value.
func UpdateNoCache(array []int64, index int, value int64) {
	array[index] = value
}

// RangeSumWithCache returns the cached sum on a hit, otherwise computes it,
// stores it in the cache and returns it.
func RangeSumWithCache(cache *LRUCache, array []int64, left, right int) int64 {
	key := RangeKey{Left: left, Right: right}
	if cached := cache.Get(key); cached != -1 {
		return cached
	}

	sum := RangeSumNoCache(array, left, right)
	cache.Put(key, sum)
	return sum
}

// UpdateWithCache updates the array and evicts every cached range that
// contains index, via a linear scan over the cache's keys.
func UpdateWithCache(cache *LRUCache, array []int64, index int, value int64) {
	array[index] = value
	for _, key := range cache.Keys() {
		if key.Left <= index && index <= key.Right {
			cache.Remove(key)
		}
	}
}

// QueryKind distinguishes the two query types.
type QueryKind int

const (
	QueryRange QueryKind = iota
	QueryUpdate
)

// Query holds either a Range(left, right) or an Update(index, value) request.
// For QueryRange, A=left, B=right. For QueryUpdate, A=index, B=value.
type Query struct {
	Kind QueryKind
	A, B int
}

// MakeQueries mirrors the reference Python generator: a small pool of "hot"
// ranges accounts for most Range queries, with the rest spread uniformly at
// random, and a small fraction of queries are Updates.
func MakeQueries(rng *rand.Rand, n, q, hotPool int, pHot, pUpdate float64) []Query {
	type hotRange struct{ left, right int }

	hot := make([]hotRange, hotPool)
	for i := range hot {
		hot[i] = hotRange{
			left:  rng.Intn(n/2 + 1),
			right: n/2 + rng.Intn(n-n/2),
		}
	}

	queries := make([]Query, 0, q)
	for i := 0; i < q; i++ {
		if rng.Float64() < pUpdate {
			idx := rng.Intn(n)
			val := 1 + rng.Intn(100)
			queries = append(queries, Query{Kind: QueryUpdate, A: idx, B: val})
			continue
		}

		var left, right int
		if rng.Float64() < pHot {
			r := hot[rng.Intn(hotPool)]
			left, right = r.left, r.right
		} else {
			left = rng.Intn(n)
			right = left + rng.Intn(n-left)
		}
		queries = append(queries, Query{Kind: QueryRange, A: left, B: right})
	}

	return queries
}
