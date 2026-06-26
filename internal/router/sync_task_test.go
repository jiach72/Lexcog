package router

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/application/service"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/hibiken/asynq"
)

func TestSyncTaskExecutorInjectsRetryMetadataPerAttempt(t *testing.T) {
	executor := NewSyncTaskExecutor()
	executor.sleep = func(time.Duration) {}

	type observedAttempt struct {
		retryCount int
		maxRetry   int
		isFinal    bool
	}
	observed := make(chan observedAttempt, 3)

	executor.RegisterHandler("document:process", func(ctx context.Context, _ *asynq.Task) error {
		retryCount, retryOK := types.TaskRetryCountFromContext(ctx)
		maxRetry, maxOK := types.TaskMaxRetryFromContext(ctx)
		if !retryOK || !maxOK {
			t.Fatalf("retry metadata missing: retry_ok=%v max_ok=%v", retryOK, maxOK)
		}
		observed <- observedAttempt{
			retryCount: retryCount,
			maxRetry:   maxRetry,
			isFinal:    types.IsFinalTaskAttempt(ctx),
		}
		if retryCount < maxRetry {
			return errors.New("retry me")
		}
		return nil
	})

	if _, err := executor.Enqueue(asynq.NewTask("document:process", nil), asynq.MaxRetry(2)); err != nil {
		t.Fatalf("enqueue: %v", err)
	}

	for i := 0; i < 3; i++ {
		select {
		case got := <-observed:
			if got.retryCount != i || got.maxRetry != 2 {
				t.Fatalf("attempt %d metadata = %d/%d, want %d/2", i, got.retryCount, got.maxRetry, i)
			}
			wantFinal := i == 2
			if got.isFinal != wantFinal {
				t.Fatalf("attempt %d final = %v, want %v", i, got.isFinal, wantFinal)
			}
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for attempt %d", i)
		}
	}
}

func TestSyncTaskRetryDelayUsesShortBackoffForModelGatewayPressure(t *testing.T) {
	err := service.ErrModelGatewayBackpressure

	got := syncTaskRetryDelay(4, err)

	if got < time.Second {
		t.Fatalf("delay = %s, want at least 1s", got)
	}
	if got > modelGatewayBackpressureMaxDelay+modelGatewayBackpressureJitterRange {
		t.Fatalf("delay = %s, want model gateway short backoff cap", got)
	}
}
