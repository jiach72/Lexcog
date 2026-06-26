package gateway

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/sony/gobreaker/v2"
)

var ErrCircuitOpen = errors.New("model gateway circuit is open")

type BreakerOptions struct {
	Enabled          bool
	FailureThreshold uint32
	OpenTimeout      time.Duration
	ResetInterval    time.Duration
}

type breakerRegistry struct {
	mu       sync.Mutex
	breakers map[string]*gobreaker.TwoStepCircuitBreaker[struct{}]
}

func newBreakerRegistry() *breakerRegistry {
	return &breakerRegistry{
		breakers: make(map[string]*gobreaker.TwoStepCircuitBreaker[struct{}]),
	}
}

var defaultBreakers = newBreakerRegistry()

func DefaultBreakerOptions() BreakerOptions {
	return BreakerOptions{
		Enabled:          true,
		FailureThreshold: 3,
		OpenTimeout:      30 * time.Second,
		ResetInterval:    time.Minute,
	}
}

func DoWithBreaker(ctx context.Context, key string, opts BreakerOptions, fn func(context.Context) error) error {
	return defaultBreakers.do(ctx, key, opts, fn)
}

func AllowWithBreaker(ctx context.Context, key string, opts BreakerOptions) (func(error), error) {
	return defaultBreakers.allow(ctx, key, opts)
}

func (r *breakerRegistry) do(ctx context.Context, key string, opts BreakerOptions, fn func(context.Context) error) error {
	done, err := r.allow(ctx, key, opts)
	if err != nil {
		return err
	}
	callErr := fn(ctx)
	done(callErr)
	return callErr
}

func (r *breakerRegistry) allow(ctx context.Context, key string, opts BreakerOptions) (func(error), error) {
	if !opts.Enabled {
		return func(error) {}, nil
	}
	breaker := r.breaker(key, opts)
	done, err := breaker.Allow()
	if err != nil {
		emitEvent(ctx, Event{
			Type:  EventCircuitOpen,
			Key:   providerModelKeyFromGateKey(key),
			Error: err.Error(),
		})
		return nil, fmt.Errorf("%w: %s", ErrCircuitOpen, providerModelKeyFromGateKey(key))
	}
	return done, nil
}

func (r *breakerRegistry) breaker(key string, opts BreakerOptions) *gobreaker.TwoStepCircuitBreaker[struct{}] {
	key = strings.TrimSpace(key)
	if key == "" {
		key = "default"
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if breaker, ok := r.breakers[key]; ok {
		return breaker
	}
	if opts.FailureThreshold == 0 {
		opts.FailureThreshold = 3
	}
	if opts.OpenTimeout <= 0 {
		opts.OpenTimeout = 30 * time.Second
	}
	if opts.ResetInterval <= 0 {
		opts.ResetInterval = time.Minute
	}
	breaker := gobreaker.NewTwoStepCircuitBreaker[struct{}](gobreaker.Settings{
		Name:        key,
		MaxRequests: 1,
		Interval:    opts.ResetInterval,
		Timeout:     opts.OpenTimeout,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= opts.FailureThreshold
		},
		IsSuccessful: func(err error) bool {
			return err == nil || !IsRetryableGatewayError(err)
		},
		OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
			emitEvent(context.Background(), Event{
				Type:      EventCircuitChanged,
				Key:       providerModelKeyFromGateKey(name),
				FromState: from.String(),
				ToState:   to.String(),
			})
		},
	})
	r.breakers[key] = breaker
	return breaker
}

func IsRetryableGatewayError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrQueueFull) ||
		errors.Is(err, ErrCircuitOpen) ||
		errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	if errors.Is(err, context.Canceled) {
		return false
	}
	var retryable *RetryableStatusError
	if errors.As(err, &retryable) {
		return IsRetryableStatusCode(retryable.StatusCode)
	}
	return isRetryableErrorText(err.Error())
}

type RetryableStatusError struct {
	StatusCode int
}

func (e *RetryableStatusError) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("retryable HTTP status %d", e.StatusCode)
}

func retryableStatusErrorFromResponse(resp *http.Response) error {
	if resp == nil || !IsRetryableStatusCode(resp.StatusCode) {
		return nil
	}
	return &RetryableStatusError{StatusCode: resp.StatusCode}
}

func isRetryableErrorText(value string) bool {
	msg := strings.ToLower(value)
	return strings.Contains(msg, "status code: 408") ||
		strings.Contains(msg, "status 408") ||
		strings.Contains(msg, "status code: 429") ||
		strings.Contains(msg, "status 429") ||
		strings.Contains(msg, "status code: 500") ||
		strings.Contains(msg, "status 500") ||
		strings.Contains(msg, "status code: 502") ||
		strings.Contains(msg, "status 502") ||
		strings.Contains(msg, "status code: 503") ||
		strings.Contains(msg, "status 503") ||
		strings.Contains(msg, "status code: 504") ||
		strings.Contains(msg, "status 504") ||
		strings.Contains(msg, "too many requests") ||
		strings.Contains(msg, "rate limit") ||
		strings.Contains(msg, "queue is full") ||
		strings.Contains(msg, "queue full") ||
		strings.Contains(msg, "connection reset") ||
		strings.Contains(msg, "timeout") ||
		strings.Contains(msg, http.StatusText(http.StatusBadGateway)) ||
		strings.Contains(msg, http.StatusText(http.StatusServiceUnavailable)) ||
		strings.Contains(msg, http.StatusText(http.StatusGatewayTimeout))
}
