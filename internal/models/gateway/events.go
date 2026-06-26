package gateway

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const (
	EventQueueFull        = "queue_full"
	EventRetryScheduled   = "retry_scheduled"
	EventRetryExhausted   = "retry_exhausted"
	EventCircuitOpen      = "circuit_open"
	EventCircuitChanged   = "circuit_changed"
	EventFallbackSelected = "fallback_selected"
)

type Event struct {
	Type         string
	Key          string
	Attempt      int
	MaxRetries   int
	StatusCode   int
	RetryAfterMS int64
	Error        string
	QueueDepth   int64
	Concurrency  int64
	Priority     string
	FromState    string
	ToState      string
}

type EventSink func(context.Context, Event)

type eventSinkContextKey struct{}
type eventKeyContextKey struct{}

func WithEventSink(ctx context.Context, sink EventSink) context.Context {
	if sink == nil {
		return ctx
	}
	return context.WithValue(ctx, eventSinkContextKey{}, sink)
}

func eventSinkFromContext(ctx context.Context) (EventSink, bool) {
	sink, ok := ctx.Value(eventSinkContextKey{}).(EventSink)
	return sink, ok && sink != nil
}

func WithEventKey(ctx context.Context, key string) context.Context {
	key = strings.TrimSpace(key)
	if key == "" {
		return ctx
	}
	return context.WithValue(ctx, eventKeyContextKey{}, key)
}

func eventKeyFromContext(ctx context.Context) string {
	key, _ := ctx.Value(eventKeyContextKey{}).(string)
	return providerModelKeyFromGateKey(key)
}

func emitEvent(ctx context.Context, event Event) {
	sink, ok := eventSinkFromContext(ctx)
	if !ok {
		return
	}
	if event.Key == "" {
		event.Key = eventKeyFromContext(ctx)
	}
	sink(ctx, event)
}

func EmitEvent(ctx context.Context, event Event) {
	emitEvent(ctx, event)
}

func providerModelKeyFromGateKey(key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return "default"
	}
	if beforeLimit, _, ok := strings.Cut(key, "|limit="); ok {
		key = beforeLimit
	}
	if afterTenant, ok := strings.CutPrefix(key, "tenant:"); ok {
		parts := strings.SplitN(afterTenant, ":", 2)
		if len(parts) == 2 && parts[1] != "" {
			return parts[1]
		}
	}
	return key
}

func eventFromHTTPResponse(eventType string, key string, attempt int, maxRetries int, resp *http.Response, wait time.Duration) Event {
	statusCode := 0
	if resp != nil {
		statusCode = resp.StatusCode
	}
	return Event{
		Type:         eventType,
		Key:          providerModelKeyFromGateKey(key),
		Attempt:      attempt + 1,
		MaxRetries:   maxRetries,
		StatusCode:   statusCode,
		RetryAfterMS: wait.Milliseconds(),
	}
}

func eventFromError(eventType string, key string, attempt int, maxRetries int, err error, wait time.Duration) Event {
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	return Event{
		Type:         eventType,
		Key:          providerModelKeyFromGateKey(key),
		Attempt:      attempt + 1,
		MaxRetries:   maxRetries,
		Error:        truncateEventError(msg),
		RetryAfterMS: wait.Milliseconds(),
	}
}

func truncateEventError(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 512 {
		return value
	}
	return fmt.Sprintf("%s...", value[:512])
}
