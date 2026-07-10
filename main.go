package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	runLRUCacheDemo()
	fmt.Println()
	runRateLimiterDemo()
}

func runLRUCacheDemo() {
	const (
		n        = 100_000
		q        = 50_000
		cacheCap = 1000
		hotPool  = 30
		pHot     = 0.95
		pUpdate  = 0.03
	)

	fmt.Println("=== Завдання 1: LRU-кеш для Range-запитів ===")

	rng := rand.New(rand.NewSource(42))

	baseArray := make([]int64, n)
	for i := range baseArray {
		baseArray[i] = int64(1 + rng.Intn(1000))
	}
	queries := MakeQueries(rng, n, q, hotPool, pHot, pUpdate)

	noCacheArray := append([]int64(nil), baseArray...)
	withCacheArray := append([]int64(nil), baseArray...)

	start := time.Now()
	for _, query := range queries {
		if query.Kind == QueryUpdate {
			UpdateNoCache(noCacheArray, query.A, int64(query.B))
		} else {
			RangeSumNoCache(noCacheArray, query.A, query.B)
		}
	}
	noCacheDuration := time.Since(start)

	cache := NewLRUCache(cacheCap)
	start = time.Now()
	for _, query := range queries {
		if query.Kind == QueryUpdate {
			UpdateWithCache(cache, withCacheArray, query.A, int64(query.B))
		} else {
			RangeSumWithCache(cache, withCacheArray, query.A, query.B)
		}
	}
	withCacheDuration := time.Since(start)

	speedup := noCacheDuration.Seconds() / withCacheDuration.Seconds()
	fmt.Printf("Без кешу : %5.2f c\n", noCacheDuration.Seconds())
	fmt.Printf("LRU-кеш  : %5.2f c  (прискорення ×%.1f)\n", withCacheDuration.Seconds(), speedup)
}

func runRateLimiterDemo() {
	fmt.Println("=== Завдання 2: Sliding Window Rate Limiter ===")
	limiter := NewSlidingWindowRateLimiter(10*time.Second, 1)
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	fmt.Println("\n=== Симуляція потоку повідомлень ===")
	simulateMessages(limiter, rng, 1, 10)

	fmt.Println("\nОчікуємо 4 секунди...")
	time.Sleep(4 * time.Second)

	fmt.Println("\n=== Нова серія повідомлень після очікування ===")
	simulateMessages(limiter, rng, 11, 20)
}

func simulateMessages(limiter *SlidingWindowRateLimiter, rng *rand.Rand, from, to int) {
	for messageID := from; messageID <= to; messageID++ {
		userID := messageID%5 + 1
		userKey := fmt.Sprint(userID)

		result := limiter.RecordMessage(userKey)
		waitTime := limiter.TimeUntilNextAllowed(userKey)

		status := "✓"
		if !result {
			status = fmt.Sprintf("× (очікування %.1fс)", waitTime)
		}
		fmt.Printf("Повідомлення %2d | Користувач %d | %s\n", messageID, userID, status)

		time.Sleep(time.Duration(100+rng.Intn(900)) * time.Millisecond)
	}
}
