package gateway

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
)

func TestParseRetryAfter(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 6, 26, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name     string
		header   string
		fallback time.Duration
		want     time.Duration
	}{
		{name: "empty uses fallback", fallback: 2 * time.Second, want: 2 * time.Second},
		{name: "seconds", header: "3", fallback: time.Second, want: 3 * time.Second},
		{name: "zero yields minimum wait", header: "0", fallback: time.Second, want: 100 * time.Millisecond},
		{name: "http date", header: now.Add(5 * time.Second).UTC().Format(http.TimeFormat), fallback: time.Second, want: 5 * time.Second},
		{name: "past http date yields minimum wait", header: now.Add(-time.Second).UTC().Format(http.TimeFormat), fallback: time.Second, want: 100 * time.Millisecond},
		{name: "surrounding spaces", header: " 2 ", fallback: time.Second, want: 2 * time.Second},
		{name: "invalid uses fallback", header: "later", fallback: 150 * time.Millisecond, want: 150 * time.Millisecond},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := parseRetryAfterAt(tt.header, tt.fallback, now)
			if got != tt.want {
				t.Fatalf("ParseRetryAfter(%q) = %s, want %s", tt.header, got, tt.want)
			}
		})
	}
}

func TestDoWithRetryRetries429AndHonorsRetryAfter(t *testing.T) {
	t.Parallel()

	attempts := 0
	resp, err := DoWithRetry(context.Background(), Policy{
		MaxRetries: 2,
		BaseDelay:  time.Hour,
		MaxDelay:   time.Hour,
		Sleep:      func(context.Context, time.Duration) error { return nil },
	}, func(context.Context) (*http.Response, error) {
		attempts++
		if attempts == 1 {
			return &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Header:     http.Header{"Retry-After": []string{"0"}},
				Body:       http.NoBody,
			}, nil
		}
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
	})

	if err != nil {
		t.Fatalf("DoWithRetry returned error: %v", err)
	}
	if resp == nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("resp status = %v, want 200", resp)
	}
	if attempts != 2 {
		t.Fatalf("attempts = %d, want 2", attempts)
	}
}

func TestDoWithRetryEmitsRetryEvents(t *testing.T) {
	t.Parallel()

	var events []Event
	ctx := WithEventKey(context.Background(), "tenant:42:zhipu:glm")
	ctx = WithEventSink(ctx, func(_ context.Context, event Event) {
		events = append(events, event)
	})

	attempts := 0
	resp, err := DoWithRetry(ctx, Policy{
		MaxRetries: 1,
		BaseDelay:  time.Hour,
		MaxDelay:   time.Hour,
		Sleep:      func(context.Context, time.Duration) error { return nil },
	}, func(context.Context) (*http.Response, error) {
		attempts++
		if attempts == 1 {
			return &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Header:     http.Header{"Retry-After": []string{"0"}},
				Body:       http.NoBody,
			}, nil
		}
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
	})

	if err != nil {
		t.Fatalf("DoWithRetry returned error: %v", err)
	}
	if resp == nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("resp status = %v, want 200", resp)
	}
	if len(events) != 1 {
		t.Fatalf("events = %+v, want 1 retry event", events)
	}
	if events[0].Type != EventRetryScheduled {
		t.Fatalf("event type = %q, want %q", events[0].Type, EventRetryScheduled)
	}
	if events[0].Key != "zhipu:glm" {
		t.Fatalf("event key = %q, want zhipu:glm", events[0].Key)
	}
	if events[0].StatusCode != http.StatusTooManyRequests {
		t.Fatalf("event status = %d, want 429", events[0].StatusCode)
	}
	if events[0].RetryAfterMS != int64(100*time.Millisecond/time.Millisecond) {
		t.Fatalf("event retry_after_ms = %d, want 100", events[0].RetryAfterMS)
	}
}

func TestDoWithRetryEmitsRetryExhausted(t *testing.T) {
	t.Parallel()

	var events []Event
	ctx := WithEventKey(context.Background(), "tenant:42:zhipu:glm")
	ctx = WithEventSink(ctx, func(_ context.Context, event Event) {
		events = append(events, event)
	})

	resp, err := DoWithRetry(ctx, Policy{
		MaxRetries: 1,
		BaseDelay:  time.Millisecond,
		MaxDelay:   time.Millisecond,
		Sleep:      func(context.Context, time.Duration) error { return nil },
	}, func(context.Context) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusTooManyRequests, Body: http.NoBody}, nil
	})

	var retryErr *RetryableStatusError
	if !errors.As(err, &retryErr) {
		t.Fatalf("DoWithRetry error = %v, want RetryableStatusError", err)
	}
	if resp == nil || resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("resp status = %v, want 429", resp)
	}
	if len(events) != 2 {
		t.Fatalf("events = %+v, want scheduled + exhausted", events)
	}
	if events[1].Type != EventRetryExhausted {
		t.Fatalf("event type = %q, want %q", events[1].Type, EventRetryExhausted)
	}
	if events[1].StatusCode != http.StatusTooManyRequests {
		t.Fatalf("event status = %d, want 429", events[1].StatusCode)
	}
}

func TestDoWithRetryDoesNotRetryNonRetryable4xx(t *testing.T) {
	t.Parallel()

	attempts := 0
	resp, err := DoWithRetry(context.Background(), Policy{
		MaxRetries: 3,
		Sleep:      func(context.Context, time.Duration) error { return nil },
	}, func(context.Context) (*http.Response, error) {
		attempts++
		return &http.Response{StatusCode: http.StatusBadRequest, Body: http.NoBody}, nil
	})

	if err != nil {
		t.Fatalf("DoWithRetry returned error: %v", err)
	}
	if resp == nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("resp status = %v, want 400", resp)
	}
	if attempts != 1 {
		t.Fatalf("attempts = %d, want 1", attempts)
	}
}

func TestDoWithRetryRetriesTransportError(t *testing.T) {
	t.Parallel()

	attempts := 0
	resp, err := DoWithRetry(context.Background(), Policy{
		MaxRetries: 1,
		BaseDelay:  time.Millisecond,
		MaxDelay:   time.Millisecond,
		Sleep:      func(context.Context, time.Duration) error { return nil },
	}, func(context.Context) (*http.Response, error) {
		attempts++
		if attempts == 1 {
			return nil, errors.New("connection reset")
		}
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
	})

	if err != nil {
		t.Fatalf("DoWithRetry returned error: %v", err)
	}
	if resp == nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("resp status = %v, want 200", resp)
	}
	if attempts != 2 {
		t.Fatalf("attempts = %d, want 2", attempts)
	}
}

func TestIsRetryableGatewayErrorClassifiesCapacityAndTransientFailures(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		err  error
	}{
		{name: "queue full", err: ErrQueueFull},
		{name: "circuit open", err: ErrCircuitOpen},
		{name: "status 429 text", err: errors.New("upstream status code: 429")},
		{name: "status 503 text", err: errors.New("upstream status code: 503 service unavailable")},
		{name: "deadline exceeded", err: context.DeadlineExceeded},
	}

	for _, tt := range cases {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if !IsRetryableGatewayError(tt.err) {
				t.Fatalf("IsRetryableGatewayError(%v) = false, want true", tt.err)
			}
		})
	}
}

func TestIsRetryableGatewayErrorRejectsClientConfigurationFailures(t *testing.T) {
	t.Parallel()

	for _, err := range []error{
		errors.New("API request failed with status 400: bad request"),
		errors.New("authentication failed: invalid API key"),
		context.Canceled,
	} {
		if IsRetryableGatewayError(err) {
			t.Fatalf("IsRetryableGatewayError(%v) = true, want false", err)
		}
	}
}

func TestLimiterSerializesByKey(t *testing.T) {
	t.Parallel()

	limiter := NewLimiter(1)
	started := make(chan struct{})
	release := make(chan struct{})
	secondEntered := make(chan struct{})

	go func() {
		_ = limiter.Do(context.Background(), "zhipu:glm", func() error {
			close(started)
			<-release
			return nil
		})
	}()

	<-started
	done := make(chan error, 1)
	go func() {
		done <- limiter.Do(context.Background(), "zhipu:glm", func() error {
			close(secondEntered)
			return nil
		})
	}()

	select {
	case <-secondEntered:
		t.Fatal("second call entered before first released")
	case <-time.After(20 * time.Millisecond):
	}

	close(release)

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("limiter.Do returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("second call did not complete")
	}
}

func TestLimiterUsesRuntimeEntitlementsFromContext(t *testing.T) {
	t.Parallel()

	limiter := NewLimiter(4)
	ctx := types.WithModelRuntimeEntitlements(context.Background(), &types.ModelRuntimeEntitlements{
		TenantID:                42,
		PlanCode:                "lite",
		ModelConcurrentRequests: 1,
		ModelQueueDepth:         1,
		ModelQueuePriority:      "low",
	})

	key := TenantModelKeyFromContext(ctx, "zhipu:glm")
	opts := ModelLimitOptionsFromContext(ctx, 4)
	if key != "tenant:42:zhipu:glm" {
		t.Fatalf("TenantModelKeyFromContext = %q", key)
	}
	if opts.Concurrency != 1 || opts.QueueDepth != 1 || opts.Priority != "low" {
		t.Fatalf("ModelLimitOptionsFromContext = %+v", opts)
	}

	started := make(chan struct{})
	release := make(chan struct{})
	go func() {
		_ = limiter.DoWithOptions(ctx, key, opts, func() error {
			close(started)
			<-release
			return nil
		})
	}()
	<-started

	queued := make(chan struct{})
	queuedDone := make(chan error, 1)
	go func() {
		queuedDone <- limiter.DoWithOptions(ctx, key, opts, func() error {
			close(queued)
			return nil
		})
	}()

	select {
	case <-queued:
		t.Fatal("queued call entered before first call released")
	case <-time.After(20 * time.Millisecond):
	}
	waitingKey := "tenant:42:zhipu:glm|limit=1"
	requireEventually(t, time.Second, func() bool {
		return limiter.Waiting(waitingKey) == 1
	})

	err := limiter.DoWithOptions(ctx, key, opts, func() error {
		t.Fatal("third call should not enter when queue is full")
		return nil
	})
	if !errors.Is(err, ErrQueueFull) {
		t.Fatalf("third call error = %v, want ErrQueueFull", err)
	}

	close(release)
	select {
	case err := <-queuedDone:
		if err != nil {
			t.Fatalf("queued call returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("queued call did not complete")
	}
}

func TestLimiterEmitsQueueFullEvent(t *testing.T) {
	t.Parallel()

	limiter := NewLimiter(1)
	var events []Event
	ctx := WithEventSink(context.Background(), func(_ context.Context, event Event) {
		events = append(events, event)
	})
	opts := LimitOptions{Concurrency: 1, QueueDepth: 0, Priority: "low"}

	started := make(chan struct{})
	release := make(chan struct{})
	go func() {
		_ = limiter.DoWithOptions(ctx, "tenant:42:zhipu:glm", opts, func() error {
			close(started)
			<-release
			return nil
		})
	}()
	<-started

	err := limiter.DoWithOptions(ctx, "tenant:42:zhipu:glm", opts, func() error {
		t.Fatal("second call should not enter when queue depth is zero")
		return nil
	})
	close(release)

	if !errors.Is(err, ErrQueueFull) {
		t.Fatalf("error = %v, want ErrQueueFull", err)
	}
	if len(events) != 1 {
		t.Fatalf("events = %+v, want 1 queue full event", events)
	}
	if events[0].Type != EventQueueFull {
		t.Fatalf("event type = %q, want %q", events[0].Type, EventQueueFull)
	}
	if events[0].Key != "zhipu:glm" {
		t.Fatalf("event key = %q, want zhipu:glm", events[0].Key)
	}
	if events[0].Concurrency != 1 || events[0].QueueDepth != 0 || events[0].Priority != "low" {
		t.Fatalf("event capacity fields = %+v", events[0])
	}
}

func TestLimiterPrioritizesQueuedRequests(t *testing.T) {
	limiter := NewLimiter(1)
	key := "tenant:42:zhipu:glm"
	waitingKey := key + "|limit=1"

	firstRelease, err := limiter.AcquireWithOptions(context.Background(), key, LimitOptions{
		Concurrency: 1,
		QueueDepth:  10,
		Priority:    "normal",
	})
	if err != nil {
		t.Fatalf("first acquire returned error: %v", err)
	}

	entered := make(chan string, 3)
	errs := make(chan error, 3)
	done := make(chan struct{}, 3)
	releases := map[string]chan struct{}{
		"low":    make(chan struct{}),
		"normal": make(chan struct{}),
		"high":   make(chan struct{}),
	}
	startWaiter := func(label string) {
		go func() {
			release, err := limiter.AcquireWithOptions(context.Background(), key, LimitOptions{
				Concurrency: 1,
				QueueDepth:  10,
				Priority:    label,
			})
			if err != nil {
				errs <- err
				done <- struct{}{}
				return
			}
			entered <- label
			<-releases[label]
			release()
			done <- struct{}{}
		}()
	}

	startWaiter("low")
	requireEventually(t, time.Second, func() bool { return limiter.Waiting(waitingKey) == 1 })
	startWaiter("normal")
	requireEventually(t, time.Second, func() bool { return limiter.Waiting(waitingKey) == 2 })
	startWaiter("high")
	requireEventually(t, time.Second, func() bool { return limiter.Waiting(waitingKey) == 3 })

	firstRelease()

	wantOrder := []string{"high", "normal", "low"}
	for _, want := range wantOrder {
		select {
		case got := <-entered:
			if got != want {
				t.Fatalf("queued request order = %q, want %q", got, want)
			}
			close(releases[got])
		case err := <-errs:
			t.Fatalf("queued request returned error: %v", err)
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for %s priority request to enter", want)
		}
	}

	for range wantOrder {
		select {
		case <-done:
		case err := <-errs:
			t.Fatalf("queued request returned error: %v", err)
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for queued request to finish")
		}
	}
}
func TestBreakerOpensAfterRetryableFailures(t *testing.T) {
	t.Parallel()

	registry := newBreakerRegistry()
	var events []Event
	ctx := WithEventSink(context.Background(), func(_ context.Context, event Event) {
		events = append(events, event)
	})
	opts := BreakerOptions{
		Enabled:          true,
		FailureThreshold: 2,
		OpenTimeout:      time.Hour,
		ResetInterval:    time.Hour,
	}
	key := "tenant:42:zhipu:glm"

	for range 2 {
		err := registry.do(ctx, key, opts, func(context.Context) error {
			return &RetryableStatusError{StatusCode: http.StatusTooManyRequests}
		})
		var retryErr *RetryableStatusError
		if !errors.As(err, &retryErr) {
			t.Fatalf("registry.do error = %v, want RetryableStatusError", err)
		}
	}

	err := registry.do(ctx, key, opts, func(context.Context) error {
		t.Fatal("open circuit should not call upstream")
		return nil
	})
	if !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("registry.do error = %v, want ErrCircuitOpen", err)
	}

	var sawOpen bool
	for _, event := range events {
		if event.Type == EventCircuitOpen {
			sawOpen = true
			if event.Key != "zhipu:glm" {
				t.Fatalf("circuit open key = %q, want zhipu:glm", event.Key)
			}
		}
	}
	if !sawOpen {
		t.Fatalf("events = %+v, want circuit_open event", events)
	}
}

func requireEventually(t *testing.T, timeout time.Duration, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("condition did not become true before timeout")
}
