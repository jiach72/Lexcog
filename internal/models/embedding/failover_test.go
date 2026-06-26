package embedding

import (
	"context"
	"errors"
	"testing"

	"github.com/Tencent/WeKnora/internal/models/gateway"
)

type failoverEmbedderStub struct {
	modelID    string
	dimensions int
	err        error
	calls      int
}

func (e *failoverEmbedderStub) Embed(context.Context, string) ([]float32, error) {
	e.calls++
	if e.err != nil {
		return nil, e.err
	}
	return make([]float32, e.dimensions), nil
}

func (e *failoverEmbedderStub) BatchEmbed(_ context.Context, texts []string) ([][]float32, error) {
	e.calls++
	if e.err != nil {
		return nil, e.err
	}
	out := make([][]float32, len(texts))
	for i := range out {
		out[i] = make([]float32, e.dimensions)
	}
	return out, nil
}

func (e *failoverEmbedderStub) BatchEmbedWithPool(ctx context.Context, model Embedder, texts []string) ([][]float32, error) {
	return model.BatchEmbed(ctx, texts)
}

func (e *failoverEmbedderStub) GetModelName() string { return e.modelID }
func (e *failoverEmbedderStub) GetDimensions() int   { return e.dimensions }
func (e *failoverEmbedderStub) GetModelID() string   { return e.modelID }

func TestFailoverEmbedderFallsBackOnRetryableGatewayError(t *testing.T) {
	primary := &failoverEmbedderStub{
		modelID:    "primary",
		dimensions: 3,
		err:        errors.New("upstream status code: 429"),
	}
	fallback := &failoverEmbedderStub{modelID: "fallback", dimensions: 3}
	model := NewFailoverEmbedder("primary", []Embedder{primary, fallback})

	got, err := model.BatchEmbed(context.Background(), []string{"hello"})
	if err != nil {
		t.Fatalf("BatchEmbed returned error: %v", err)
	}
	if len(got) != 1 || len(got[0]) != 3 {
		t.Fatalf("BatchEmbed result = %#v, want one 3-d vector", got)
	}
	if primary.calls != 1 || fallback.calls != 1 {
		t.Fatalf("calls primary=%d fallback=%d, want 1/1", primary.calls, fallback.calls)
	}
}

func TestFailoverEmbedderStopsOnNonRetryableGatewayError(t *testing.T) {
	primaryErr := errors.New("API request failed with status 400: bad request")
	primary := &failoverEmbedderStub{modelID: "primary", dimensions: 3, err: primaryErr}
	fallback := &failoverEmbedderStub{modelID: "fallback", dimensions: 3}
	model := NewFailoverEmbedder("primary", []Embedder{primary, fallback})

	got, err := model.BatchEmbed(context.Background(), []string{"hello"})
	if err == nil {
		t.Fatal("expected non-retryable error")
	}
	if got != nil {
		t.Fatalf("BatchEmbed result = %#v, want nil", got)
	}
	if !errors.Is(err, primaryErr) {
		t.Fatalf("error = %v, want primary error", err)
	}
	if fallback.calls != 0 {
		t.Fatalf("fallback calls = %d, want 0", fallback.calls)
	}
}

func TestFailoverEmbedderEmitsFallbackSelectedEvent(t *testing.T) {
	primary := &failoverEmbedderStub{
		modelID:    "primary",
		dimensions: 3,
		err:        gateway.ErrQueueFull,
	}
	fallback := &failoverEmbedderStub{modelID: "fallback", dimensions: 3}
	model := NewFailoverEmbedder("primary", []Embedder{primary, fallback})
	var events []gateway.Event
	ctx := gateway.WithEventSink(context.Background(), func(_ context.Context, event gateway.Event) {
		events = append(events, event)
	})

	if _, err := model.Embed(ctx, "hello"); err != nil {
		t.Fatalf("Embed returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("events = %+v, want one fallback event", events)
	}
	if events[0].Type != gateway.EventFallbackSelected {
		t.Fatalf("event type = %q, want %q", events[0].Type, gateway.EventFallbackSelected)
	}
	if events[0].Key != "fallback" {
		t.Fatalf("event key = %q, want fallback", events[0].Key)
	}
}
