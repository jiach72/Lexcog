package embedding

import (
	"context"
	"fmt"

	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/models/gateway"
)

type failoverEmbedder struct {
	primaryID string
	models    []Embedder
}

func NewFailoverEmbedder(primaryID string, models []Embedder) Embedder {
	if len(models) == 0 {
		return nil
	}
	if len(models) == 1 {
		return models[0]
	}
	return &failoverEmbedder{primaryID: primaryID, models: models}
}

func (e *failoverEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	var lastErr error
	for index, model := range e.models {
		if model == nil {
			continue
		}
		result, err := model.Embed(ctx, text)
		if err == nil {
			e.logSelected(ctx, index, model)
			return result, nil
		}
		lastErr = err
		logger.Warnf(ctx, "Embedding model candidate %s failed: %v", model.GetModelID(), err)
		if !gateway.IsRetryableGatewayError(err) {
			return nil, err
		}
	}
	return nil, lastErr
}

func (e *failoverEmbedder) BatchEmbed(ctx context.Context, texts []string) ([][]float32, error) {
	var lastErr error
	for index, model := range e.models {
		if model == nil {
			continue
		}
		result, err := model.BatchEmbed(ctx, texts)
		if err == nil {
			e.logSelected(ctx, index, model)
			return result, nil
		}
		lastErr = err
		logger.Warnf(ctx, "Embedding model candidate %s failed: %v", model.GetModelID(), err)
		if !gateway.IsRetryableGatewayError(err) {
			return nil, err
		}
	}
	return nil, lastErr
}

func (e *failoverEmbedder) BatchEmbedWithPool(ctx context.Context, model Embedder, texts []string) ([][]float32, error) {
	target := model
	if target == nil || target == e {
		target = e
	}
	if len(e.models) == 0 || e.models[0] == nil {
		return e.BatchEmbed(ctx, texts)
	}
	return e.models[0].BatchEmbedWithPool(ctx, target, texts)
}

func (e *failoverEmbedder) GetModelName() string {
	if len(e.models) == 0 || e.models[0] == nil {
		return ""
	}
	return e.models[0].GetModelName()
}

func (e *failoverEmbedder) GetDimensions() int {
	if len(e.models) == 0 || e.models[0] == nil {
		return 0
	}
	return e.models[0].GetDimensions()
}

func (e *failoverEmbedder) GetModelID() string {
	if len(e.models) == 0 || e.models[0] == nil {
		return e.primaryID
	}
	return e.models[0].GetModelID()
}

func (e *failoverEmbedder) logSelected(ctx context.Context, index int, model Embedder) {
	if index == 0 || model == nil {
		return
	}
	logger.Warnf(ctx, "Embedding model fallback selected: primary=%s selected=%s", e.primaryID, model.GetModelID())
	gateway.EmitEvent(ctx, gateway.Event{
		Type:  gateway.EventFallbackSelected,
		Key:   model.GetModelID(),
		Error: fmt.Sprintf("embedding fallback selected: primary=%s selected=%s", e.primaryID, model.GetModelID()),
	})
}
