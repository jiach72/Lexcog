package gateway

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/Tencent/WeKnora/internal/types"
)

var ErrQueueFull = errors.New("model gateway queue is full")

type LimitOptions struct {
	Concurrency int64
	QueueDepth  int64
	Priority    string
}

type Limiter struct {
	mu    sync.Mutex
	limit int64
	gates map[string]*limitState
	seq   int64
}

type limitState struct {
	limit    int64
	inflight int64
	waiters  []*limitWaiter
}

type limitWaiter struct {
	ready    chan struct{}
	priority int
	seq      int64
	admitted bool
}

func NewLimiter(limit int64) *Limiter {
	if limit <= 0 {
		limit = 1
	}
	return &Limiter{
		limit: limit,
		gates: make(map[string]*limitState),
	}
}

func (l *Limiter) Do(ctx context.Context, key string, fn func() error) error {
	release, err := l.Acquire(ctx, key)
	if err != nil {
		return err
	}
	defer release()
	return fn()
}

func (l *Limiter) DoWithOptions(ctx context.Context, key string, opts LimitOptions, fn func() error) error {
	release, err := l.AcquireWithOptions(ctx, key, opts)
	if err != nil {
		return err
	}
	defer release()
	return fn()
}

func (l *Limiter) Acquire(ctx context.Context, key string) (func(), error) {
	return l.AcquireWithOptions(ctx, key, LimitOptions{
		Concurrency: l.limit,
		QueueDepth:  -1,
	})
}

func (l *Limiter) AcquireWithOptions(ctx context.Context, key string, opts LimitOptions) (func(), error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if key == "" {
		key = "default"
	}
	limit := opts.Concurrency
	if limit <= 0 {
		limit = l.limit
	}
	gateKey := fmt.Sprintf("%s|limit=%d", key, limit)

	l.mu.Lock()
	state := l.stateLocked(gateKey, limit)
	if state.inflight < state.limit && len(state.waiters) == 0 {
		state.inflight++
		l.mu.Unlock()
		return l.releaseFunc(gateKey), nil
	}
	if opts.QueueDepth >= 0 && state.inflight >= state.limit && int64(len(state.waiters)) >= opts.QueueDepth {
		l.mu.Unlock()
		emitEvent(ctx, Event{
			Type:        EventQueueFull,
			Key:         providerModelKeyFromGateKey(gateKey),
			QueueDepth:  opts.QueueDepth,
			Concurrency: limit,
			Priority:    opts.Priority,
		})
		return nil, ErrQueueFull
	}

	l.seq++
	waiter := &limitWaiter{
		ready:    make(chan struct{}),
		priority: priorityWeight(opts.Priority),
		seq:      l.seq,
	}
	state.waiters = append(state.waiters, waiter)
	l.scheduleLocked(state)
	l.mu.Unlock()

	select {
	case <-waiter.ready:
		return l.releaseFunc(gateKey), nil
	case <-ctx.Done():
		admitted := false
		l.mu.Lock()
		state := l.gates[gateKey]
		if waiter.admitted {
			admitted = true
		} else if state != nil {
			l.removeWaiterLocked(state, waiter)
			l.cleanupLocked(gateKey, state)
		}
		l.mu.Unlock()
		if admitted {
			l.release(gateKey)
		}
		return nil, ctx.Err()
	}
}

func (l *Limiter) Inflight(key string) int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	state := l.gates[key]
	if state == nil {
		return 0
	}
	return state.inflight
}

func (l *Limiter) Waiting(key string) int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	state := l.gates[key]
	if state == nil {
		return 0
	}
	return int64(len(state.waiters))
}

func (l *Limiter) stateLocked(key string, limit int64) *limitState {
	state, ok := l.gates[key]
	if ok {
		return state
	}
	state = &limitState{limit: limit}
	l.gates[key] = state
	return state
}

func (l *Limiter) releaseFunc(key string) func() {
	var once sync.Once
	return func() {
		once.Do(func() {
			l.release(key)
		})
	}
}

func (l *Limiter) release(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	state := l.gates[key]
	if state == nil {
		return
	}
	if state.inflight > 0 {
		state.inflight--
	}
	l.scheduleLocked(state)
	l.cleanupLocked(key, state)
}

func (l *Limiter) scheduleLocked(state *limitState) {
	for state.inflight < state.limit && len(state.waiters) > 0 {
		idx := bestWaiterIndex(state.waiters)
		waiter := state.waiters[idx]
		state.waiters = append(state.waiters[:idx], state.waiters[idx+1:]...)
		state.inflight++
		waiter.admitted = true
		close(waiter.ready)
	}
}

func (l *Limiter) removeWaiterLocked(state *limitState, waiter *limitWaiter) bool {
	for i, candidate := range state.waiters {
		if candidate == waiter {
			state.waiters = append(state.waiters[:i], state.waiters[i+1:]...)
			return true
		}
	}
	return false
}

func (l *Limiter) cleanupLocked(key string, state *limitState) {
	if state.inflight == 0 && len(state.waiters) == 0 {
		delete(l.gates, key)
	}
}

func bestWaiterIndex(waiters []*limitWaiter) int {
	best := 0
	for i := 1; i < len(waiters); i++ {
		candidate := waiters[i]
		current := waiters[best]
		if candidate.priority > current.priority || candidate.priority == current.priority && candidate.seq < current.seq {
			best = i
		}
	}
	return best
}

func priorityWeight(priority string) int {
	switch strings.ToLower(strings.TrimSpace(priority)) {
	case "dedicated", "enterprise":
		return 4
	case "high", "pro", "platform-high":
		return 3
	case "low", "lite":
		return 1
	default:
		return 2
	}
}

func ModelLimitOptionsFromContext(ctx context.Context, fallbackConcurrency int64) LimitOptions {
	if fallbackConcurrency <= 0 {
		fallbackConcurrency = 1
	}
	opts := LimitOptions{
		Concurrency: fallbackConcurrency,
		QueueDepth:  fallbackConcurrency * 2,
		Priority:    "normal",
	}
	if entitlements, ok := types.ModelRuntimeEntitlementsFromContext(ctx); ok {
		if entitlements.ModelConcurrentRequests > 0 {
			opts.Concurrency = entitlements.ModelConcurrentRequests
		}
		if entitlements.ModelQueueDepth >= 0 {
			opts.QueueDepth = entitlements.ModelQueueDepth
		}
		if entitlements.ModelQueuePriority != "" {
			opts.Priority = entitlements.ModelQueuePriority
		}
	}
	return opts
}

func ProviderLimitOptionsFromEnv(fallbackConcurrency int64) LimitOptions {
	return ProviderLimitOptionsFromEnvForKey("", fallbackConcurrency)
}

func ProviderLimitOptionsFromEnvForKey(providerModelKey string, fallbackConcurrency int64) LimitOptions {
	if fallbackConcurrency <= 0 {
		fallbackConcurrency = 1
	}
	concurrency, concurrencySet := envInt64OK("WEKNORA_MODEL_GATEWAY_PROVIDER_CONCURRENCY")
	if !concurrencySet {
		concurrency = fallbackConcurrency
	}
	if concurrency <= 0 {
		concurrency = fallbackConcurrency
	}
	queueDepth, queueDepthSet := envInt64OK("WEKNORA_MODEL_GATEWAY_PROVIDER_QUEUE_DEPTH")
	if !queueDepthSet {
		queueDepth = concurrency * 8
	}
	priority := strings.TrimSpace(os.Getenv("WEKNORA_MODEL_GATEWAY_PROVIDER_PRIORITY"))
	if priority == "" {
		priority = "platform"
	}
	for _, suffix := range providerEnvSuffixes(providerModelKey) {
		prefix := "WEKNORA_MODEL_GATEWAY_PROVIDER_" + suffix
		if n, ok := envInt64OK(prefix + "_CONCURRENCY"); ok {
			concurrency = n
			if concurrency <= 0 {
				concurrency = fallbackConcurrency
			}
			if !queueDepthSet {
				queueDepth = concurrency * 8
			}
		}
		if n, ok := envInt64OK(prefix + "_QUEUE_DEPTH"); ok {
			queueDepth = n
			queueDepthSet = true
		}
		if value := strings.TrimSpace(os.Getenv(prefix + "_PRIORITY")); value != "" {
			priority = value
		}
	}
	return LimitOptions{
		Concurrency: concurrency,
		QueueDepth:  queueDepth,
		Priority:    priority,
	}
}

func ProviderModelKey(providerModelKey string) string {
	providerModelKey = strings.TrimSpace(providerModelKey)
	if providerModelKey == "" {
		providerModelKey = "default"
	}
	return "provider:" + providerModelKey
}

func envInt64(key string, fallback int64) int64 {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fallback
	}
	return n
}

func envInt64OK(key string) (int64, bool) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return 0, false
	}
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}

func providerEnvSuffixes(providerModelKey string) []string {
	providerModelKey = providerModelKeyFromGateKey(providerModelKey)
	providerModelKey = strings.TrimPrefix(providerModelKey, "provider:")
	parts := strings.Split(providerModelKey, ":")
	if len(parts) == 0 || strings.TrimSpace(parts[0]) == "" {
		return nil
	}
	suffixes := []string{envSuffix(parts[0])}
	if len(parts) > 1 {
		suffixes = append(suffixes, envSuffix(strings.Join(parts, "_")))
	}
	out := suffixes[:0]
	seen := map[string]struct{}{}
	for _, suffix := range suffixes {
		if suffix == "" {
			continue
		}
		if _, ok := seen[suffix]; ok {
			continue
		}
		seen[suffix] = struct{}{}
		out = append(out, suffix)
	}
	return out
}

func envSuffix(value string) string {
	value = strings.ToUpper(strings.TrimSpace(value))
	var b strings.Builder
	lastUnderscore := false
	for _, r := range value {
		isAlpha := r >= 'A' && r <= 'Z'
		isDigit := r >= '0' && r <= '9'
		if isAlpha || isDigit {
			b.WriteRune(r)
			lastUnderscore = false
			continue
		}
		if !lastUnderscore {
			b.WriteByte('_')
			lastUnderscore = true
		}
	}
	return strings.Trim(b.String(), "_")
}

func TenantModelKeyFromContext(ctx context.Context, providerModelKey string) string {
	if providerModelKey == "" {
		providerModelKey = "default"
	}
	if entitlements, ok := types.ModelRuntimeEntitlementsFromContext(ctx); ok && entitlements.TenantID != 0 {
		return fmt.Sprintf("tenant:%d:%s", entitlements.TenantID, providerModelKey)
	}
	if tenantID, ok := types.TenantIDFromContext(ctx); ok && tenantID != 0 {
		return fmt.Sprintf("tenant:%d:%s", tenantID, providerModelKey)
	}
	return providerModelKey
}
