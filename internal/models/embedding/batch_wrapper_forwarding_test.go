package embedding

import (
	"context"
	"testing"
)

type batchForwardingRecorder struct {
	forwardedModel Embedder
}

func (r *batchForwardingRecorder) BatchEmbedWithPool(
	ctx context.Context,
	model Embedder,
	texts []string,
) ([][]float32, error) {
	r.forwardedModel = model
	return [][]float32{{1}}, nil
}

type batchForwardingEmbedder struct {
	recorder *batchForwardingRecorder
}

func (e *batchForwardingEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	return []float32{1}, nil
}

func (e *batchForwardingEmbedder) BatchEmbed(ctx context.Context, texts []string) ([][]float32, error) {
	result := make([][]float32, len(texts))
	for i := range texts {
		result[i] = []float32{1}
	}
	return result, nil
}

func (e *batchForwardingEmbedder) BatchEmbedWithPool(
	ctx context.Context,
	model Embedder,
	texts []string,
) ([][]float32, error) {
	return e.recorder.BatchEmbedWithPool(ctx, model, texts)
}

func (e *batchForwardingEmbedder) GetModelName() string { return "test-model" }
func (e *batchForwardingEmbedder) GetDimensions() int   { return 1 }
func (e *batchForwardingEmbedder) GetModelID() string   { return "test-model-id" }

type sentinelForwardModel struct {
	name string
}

func (m *sentinelForwardModel) Embed(ctx context.Context, text string) ([]float32, error) {
	return []float32{1}, nil
}

func (m *sentinelForwardModel) BatchEmbed(ctx context.Context, texts []string) ([][]float32, error) {
	result := make([][]float32, len(texts))
	for i := range texts {
		result[i] = []float32{1}
	}
	return result, nil
}

func (m *sentinelForwardModel) BatchEmbedWithPool(
	ctx context.Context,
	model Embedder,
	texts []string,
) ([][]float32, error) {
	return m.BatchEmbed(ctx, texts)
}

func (m *sentinelForwardModel) GetModelName() string { return m.name }
func (m *sentinelForwardModel) GetDimensions() int   { return 1 }
func (m *sentinelForwardModel) GetModelID() string   { return m.name }

func TestDebugEmbedderBatchEmbedWithPoolPreservesCallerModel(t *testing.T) {
	recorder := &batchForwardingRecorder{}
	wrapper := &debugEmbedder{
		inner: &batchForwardingEmbedder{recorder: recorder},
	}
	wantModel := &sentinelForwardModel{name: "runtime-limited"}

	if _, err := wrapper.BatchEmbedWithPool(context.Background(), wantModel, []string{"hello"}); err != nil {
		t.Fatalf("BatchEmbedWithPool returned error: %v", err)
	}
	if recorder.forwardedModel != wantModel {
		t.Fatalf("forwarded model = %T, want caller model %T", recorder.forwardedModel, wantModel)
	}
}

func TestLangfuseEmbedderBatchEmbedWithPoolPreservesCallerModel(t *testing.T) {
	recorder := &batchForwardingRecorder{}
	wrapper := &langfuseEmbedder{
		inner: &batchForwardingEmbedder{recorder: recorder},
	}
	wantModel := &sentinelForwardModel{name: "runtime-limited"}

	if _, err := wrapper.BatchEmbedWithPool(context.Background(), wantModel, []string{"hello"}); err != nil {
		t.Fatalf("BatchEmbedWithPool returned error: %v", err)
	}
	if recorder.forwardedModel != wantModel {
		t.Fatalf("forwarded model = %T, want caller model %T", recorder.forwardedModel, wantModel)
	}
}
