package gateway

import (
	"context"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	defaultMaxRetries = 3
	defaultBaseDelay  = 500 * time.Millisecond
	defaultMaxDelay   = 10 * time.Second
	defaultMinDelay   = 100 * time.Millisecond
	defaultJitterFrac = 0.2
)

type Policy struct {
	MaxRetries int
	BaseDelay  time.Duration
	MaxDelay   time.Duration
	JitterFrac float64
	Sleep      func(context.Context, time.Duration) error
}

func (p Policy) normalized() Policy {
	if p.MaxRetries < 0 {
		p.MaxRetries = 0
	}
	if p.MaxRetries == 0 {
		p.MaxRetries = defaultMaxRetries
	}
	if p.BaseDelay <= 0 {
		p.BaseDelay = defaultBaseDelay
	}
	if p.MaxDelay <= 0 {
		p.MaxDelay = defaultMaxDelay
	}
	if p.JitterFrac < 0 {
		p.JitterFrac = 0
	}
	if p.JitterFrac == 0 {
		p.JitterFrac = defaultJitterFrac
	}
	if p.Sleep == nil {
		p.Sleep = sleepCtx
	}
	return p
}

func DoWithRetry(
	ctx context.Context,
	policy Policy,
	do func(context.Context) (*http.Response, error),
) (*http.Response, error) {
	policy = policy.normalized()

	var lastResp *http.Response
	var lastErr error
	for attempt := 0; attempt <= policy.MaxRetries; attempt++ {
		resp, err := do(ctx)
		lastResp = resp
		if err == nil && !isRetryableStatus(resp) {
			return resp, nil
		}

		if err != nil {
			lastErr = err
		} else if retryErr := retryableStatusErrorFromResponse(resp); retryErr != nil {
			lastErr = retryErr
		}
		if attempt >= policy.MaxRetries {
			emitEvent(ctx, retryExhaustedEvent(eventKeyFromContext(ctx), attempt, policy.MaxRetries, resp, lastErr))
			return resp, lastErr
		}

		wait := delayForAttempt(policy, attempt)
		if resp != nil && resp.StatusCode == http.StatusTooManyRequests {
			wait = ParseRetryAfter(resp.Header.Get("Retry-After"), wait)
		}
		emitEvent(ctx, retryScheduledEvent(eventKeyFromContext(ctx), attempt, policy.MaxRetries, resp, err, wait))
		DrainAndClose(resp)
		if err := policy.Sleep(ctx, wait); err != nil {
			return nil, err
		}
	}
	return lastResp, lastErr
}

func DoErrorWithRetry(
	ctx context.Context,
	policy Policy,
	do func(context.Context) error,
	isRetryable func(error) bool,
) error {
	policy = policy.normalized()

	var lastErr error
	for attempt := 0; attempt <= policy.MaxRetries; attempt++ {
		err := do(ctx)
		if err == nil {
			return nil
		}
		lastErr = err
		if isRetryable == nil || !isRetryable(err) || attempt >= policy.MaxRetries {
			if isRetryable != nil && isRetryable(err) && attempt >= policy.MaxRetries {
				emitEvent(ctx, eventFromError(EventRetryExhausted, eventKeyFromContext(ctx), attempt, policy.MaxRetries, err, 0))
			}
			return err
		}
		wait := delayForAttempt(policy, attempt)
		emitEvent(ctx, eventFromError(EventRetryScheduled, eventKeyFromContext(ctx), attempt, policy.MaxRetries, err, wait))
		if err := policy.Sleep(ctx, wait); err != nil {
			return err
		}
	}
	return lastErr
}

func retryScheduledEvent(key string, attempt int, maxRetries int, resp *http.Response, err error, wait time.Duration) Event {
	if err != nil {
		return eventFromError(EventRetryScheduled, key, attempt, maxRetries, err, wait)
	}
	return eventFromHTTPResponse(EventRetryScheduled, key, attempt, maxRetries, resp, wait)
}

func retryExhaustedEvent(key string, attempt int, maxRetries int, resp *http.Response, err error) Event {
	if resp != nil {
		return eventFromHTTPResponse(EventRetryExhausted, key, attempt, maxRetries, resp, 0)
	}
	if err != nil {
		return eventFromError(EventRetryExhausted, key, attempt, maxRetries, err, 0)
	}
	return eventFromHTTPResponse(EventRetryExhausted, key, attempt, maxRetries, resp, 0)
}

func IsRetryableStatusCode(statusCode int) bool {
	return statusCode == http.StatusRequestTimeout ||
		statusCode == http.StatusTooManyRequests ||
		statusCode == http.StatusInternalServerError ||
		statusCode == http.StatusBadGateway ||
		statusCode == http.StatusServiceUnavailable ||
		statusCode == http.StatusGatewayTimeout
}

func ParseRetryAfter(header string, fallback time.Duration) time.Duration {
	return parseRetryAfterAt(header, fallback, time.Now())
}

func parseRetryAfterAt(header string, fallback time.Duration, now time.Time) time.Duration {
	header = strings.TrimSpace(header)
	if header == "" {
		return fallback
	}
	secs, err := strconv.Atoi(header)
	if err == nil {
		wait := time.Duration(secs) * time.Second
		if wait < defaultMinDelay {
			return defaultMinDelay
		}
		return wait
	}
	resetAt, err := http.ParseTime(header)
	if err != nil {
		return fallback
	}
	wait := resetAt.Sub(now)
	if wait < defaultMinDelay {
		return defaultMinDelay
	}
	return wait
}

func delayForAttempt(policy Policy, attempt int) time.Duration {
	delay := policy.BaseDelay << attempt
	if delay > policy.MaxDelay {
		delay = policy.MaxDelay
	}
	if policy.JitterFrac <= 0 {
		return delay
	}
	jitterRange := int64(float64(delay) * policy.JitterFrac)
	if jitterRange <= 0 {
		return delay
	}
	jitter := time.Duration(rand.Int63n(jitterRange*2+1) - jitterRange)
	delay += jitter
	if delay < defaultMinDelay {
		return defaultMinDelay
	}
	return delay
}

func isRetryableStatus(resp *http.Response) bool {
	return resp != nil && IsRetryableStatusCode(resp.StatusCode)
}

func DrainAndClose(resp *http.Response) {
	if resp == nil || resp.Body == nil {
		return
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	_ = resp.Body.Close()
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
