package middleware

import (
	"testing"
	"time"
)

func TestIPRateLimiterRejectsAfterBudget(t *testing.T) {
	limiter := newIPRateLimiter(time.Minute, 2)

	if !limiter.allow("127.0.0.1") {
		t.Fatal("first request rejected")
	}
	if !limiter.allow("127.0.0.1") {
		t.Fatal("second request rejected")
	}
	if limiter.allow("127.0.0.1") {
		t.Fatal("third request accepted")
	}
	if !limiter.allow("127.0.0.2") {
		t.Fatal("different IP should have separate budget")
	}
}
