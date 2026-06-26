package router

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/application/service"
	werrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/hibiken/asynq"
)

func TestAsynqRetryDelayFuncUsesShortBackoffForModelGatewayPressure(t *testing.T) {
	err := fmt.Errorf("embedding: %w", service.ErrModelGatewayBackpressure)

	for attempt := 1; attempt <= 5; attempt++ {
		got := asynqRetryDelayFunc(attempt, err, asynq.NewTask("document:process", nil))
		if got < time.Second {
			t.Fatalf("attempt %d delay = %s, want at least 1s", attempt, got)
		}
		if got > modelGatewayBackpressureMaxDelay+modelGatewayBackpressureJitterRange {
			t.Fatalf("attempt %d delay = %s, want capped short backoff", attempt, got)
		}
	}
}

func TestAsynqRetryDelayFuncKeepsWikiLockDelay(t *testing.T) {
	got := asynqRetryDelayFunc(3, service.ErrWikiIngestConcurrent, asynq.NewTask("wiki:ingest", nil))
	if got != wikiIngestRetryDelay {
		t.Fatalf("delay = %s, want %s", got, wikiIngestRetryDelay)
	}
}

func TestDeadLetterErrorCodePreservesModelGatewayBackpressure(t *testing.T) {
	err := fmt.Errorf("embedding: %w", service.ErrModelGatewayBackpressure)

	got := deadLetterErrorCode(err)

	if got != werrors.ErrCodeEmbeddingRateLimit {
		t.Fatalf("error code = %s, want %s", got, werrors.ErrCodeEmbeddingRateLimit)
	}
}

func TestDeadLetterErrorCodeDefaultsToTaskTimeout(t *testing.T) {
	got := deadLetterErrorCode(errors.New("boom"))

	if got != werrors.ErrCodeTaskTimeout {
		t.Fatalf("error code = %s, want %s", got, werrors.ErrCodeTaskTimeout)
	}
}
