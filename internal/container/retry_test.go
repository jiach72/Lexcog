package container

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetryWithBackoffSucceedsAfterTransientFailures(t *testing.T) {
	attempts := 0
	err := retryWithBackoff(context.Background(), retryConfig{
		Attempts: 3,
		Delay:    time.Nanosecond,
		OnRetry:  func(int, error) {},
	}, func(context.Context) error {
		attempts++
		if attempts < 3 {
			return errors.New("transient")
		}
		return nil
	})

	if err != nil {
		t.Fatalf("retryWithBackoff returned error: %v", err)
	}
	if attempts != 3 {
		t.Fatalf("attempts = %d, want 3", attempts)
	}
}

func TestRetryWithBackoffReturnsLastError(t *testing.T) {
	attempts := 0
	wantErr := errors.New("still unavailable")
	err := retryWithBackoff(context.Background(), retryConfig{
		Attempts: 2,
		Delay:    time.Nanosecond,
		OnRetry:  func(int, error) {},
	}, func(context.Context) error {
		attempts++
		return wantErr
	})

	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
	if attempts != 2 {
		t.Fatalf("attempts = %d, want 2", attempts)
	}
}

func TestRetryWithBackoffHonorsContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	attempts := 0
	err := retryWithBackoff(ctx, retryConfig{
		Attempts: 3,
		Delay:    time.Hour,
		OnRetry:  func(int, error) {},
	}, func(context.Context) error {
		attempts++
		return errors.New("transient")
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if attempts != 0 {
		t.Fatalf("attempts = %d, want 0", attempts)
	}
}
