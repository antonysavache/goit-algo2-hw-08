package main

import (
	"container/list"
	"time"
)

// SlidingWindowRateLimiter caps each user to maxRequests messages within any
// windowSize-long sliding interval. Message timestamps are kept in a deque
// (container/list, Go's equivalent of Python's collections.deque) so the
// oldest entries can be trimmed from the front in O(1).
type SlidingWindowRateLimiter struct {
	windowSize  time.Duration
	maxRequests int
	history     map[string]*list.List
}

func NewSlidingWindowRateLimiter(windowSize time.Duration, maxRequests int) *SlidingWindowRateLimiter {
	return &SlidingWindowRateLimiter{
		windowSize:  windowSize,
		maxRequests: maxRequests,
		history:     make(map[string]*list.List),
	}
}

// cleanupWindow drops timestamps that have fallen out of the window and
// removes the user's record entirely once it is empty.
func (l *SlidingWindowRateLimiter) cleanupWindow(userID string, now time.Time) {
	queue, ok := l.history[userID]
	if !ok {
		return
	}

	cutoff := now.Add(-l.windowSize)
	for queue.Len() > 0 {
		front := queue.Front()
		if front.Value.(time.Time).After(cutoff) {
			break
		}
		queue.Remove(front)
	}

	if queue.Len() == 0 {
		delete(l.history, userID)
	}
}

// CanSendMessage reports whether userID may send a message right now.
func (l *SlidingWindowRateLimiter) CanSendMessage(userID string) bool {
	now := time.Now()
	l.cleanupWindow(userID, now)

	queue, ok := l.history[userID]
	if !ok {
		return true
	}
	return queue.Len() < l.maxRequests
}

// RecordMessage attempts to record a message for userID, returning whether
// it was allowed.
func (l *SlidingWindowRateLimiter) RecordMessage(userID string) bool {
	now := time.Now()
	l.cleanupWindow(userID, now)

	queue, ok := l.history[userID]
	if ok && queue.Len() >= l.maxRequests {
		return false
	}

	if !ok {
		queue = list.New()
		l.history[userID] = queue
	}
	queue.PushBack(now)
	return true
}

// TimeUntilNextAllowed returns the number of seconds userID must still wait,
// or 0 if a message may be sent immediately.
func (l *SlidingWindowRateLimiter) TimeUntilNextAllowed(userID string) float64 {
	now := time.Now()
	l.cleanupWindow(userID, now)

	queue, ok := l.history[userID]
	if !ok || queue.Len() < l.maxRequests {
		return 0
	}

	oldest := queue.Front().Value.(time.Time)
	wait := l.windowSize - now.Sub(oldest)
	if wait < 0 {
		return 0
	}
	return wait.Seconds()
}
