package main

import (
	"testing"
	"time"
)

func TestFirstMessageIsAlwaysAllowed(t *testing.T) {
	limiter := NewSlidingWindowRateLimiter(10*time.Second, 1)

	if !limiter.CanSendMessage("u1") {
		t.Fatal("expected first message to be allowed")
	}
	if !limiter.RecordMessage("u1") {
		t.Fatal("expected first RecordMessage to succeed")
	}
}

func TestSecondMessageWithinWindowIsRejected(t *testing.T) {
	limiter := NewSlidingWindowRateLimiter(10*time.Second, 1)

	limiter.RecordMessage("u1")
	if limiter.CanSendMessage("u1") {
		t.Fatal("expected second message within the window to be rejected")
	}
	if limiter.RecordMessage("u1") {
		t.Fatal("expected RecordMessage to fail within the window")
	}
}

func TestUserRecordIsRemovedOnceWindowEmpties(t *testing.T) {
	limiter := NewSlidingWindowRateLimiter(50*time.Millisecond, 1)

	limiter.RecordMessage("u1")
	if _, ok := limiter.history["u1"]; !ok {
		t.Fatal("expected history entry right after recording")
	}

	time.Sleep(60 * time.Millisecond)
	limiter.cleanupWindow("u1", time.Now())

	if _, ok := limiter.history["u1"]; ok {
		t.Fatal("expected history entry to be removed once the window is empty")
	}
}

func TestTimeUntilNextAllowed(t *testing.T) {
	limiter := NewSlidingWindowRateLimiter(10*time.Second, 1)

	if wait := limiter.TimeUntilNextAllowed("u1"); wait != 0 {
		t.Fatalf("expected 0 wait before any message, got %f", wait)
	}

	limiter.RecordMessage("u1")
	wait := limiter.TimeUntilNextAllowed("u1")
	if wait <= 0 || wait > 10 {
		t.Fatalf("expected wait time in (0, 10], got %f", wait)
	}
}
