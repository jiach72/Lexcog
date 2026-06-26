package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/models/chat"
	"github.com/Tencent/WeKnora/internal/models/gateway"
	"github.com/Tencent/WeKnora/internal/types"
)

type failoverChat struct {
	primaryID string
	models    []chat.Chat
}

func newFailoverChat(primaryID string, models []chat.Chat) chat.Chat {
	if len(models) == 1 {
		return models[0]
	}
	return &failoverChat{primaryID: primaryID, models: models}
}

func loadFailoverChatModels(
	ctx context.Context,
	modelService interface {
		GetChatModel(context.Context, string) (chat.Chat, error)
	},
	modelIDs []string,
) (chat.Chat, error) {
	if len(modelIDs) == 0 {
		return nil, errors.New("no chat model candidates")
	}
	models := make([]chat.Chat, 0, len(modelIDs))
	var lastErr error
	for _, modelID := range dedupeModelIDs(modelIDs) {
		model, err := modelService.GetChatModel(ctx, modelID)
		if err != nil {
			lastErr = err
			logger.Warnf(ctx, "Failed to load chat model candidate %s: %v", modelID, err)
			continue
		}
		models = append(models, model)
	}
	if len(models) == 0 {
		if lastErr != nil {
			return nil, lastErr
		}
		return nil, errors.New("no chat model candidates loaded")
	}
	return newFailoverChat(modelIDs[0], models), nil
}

func dedupeModelIDs(ids []string) []string {
	out := make([]string, 0, len(ids))
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func (c *failoverChat) Chat(ctx context.Context, messages []chat.Message, opts *chat.ChatOptions) (*types.ChatResponse, error) {
	var lastErr error
	for index, model := range c.models {
		resp, err := model.Chat(ctx, messages, opts)
		if err == nil {
			c.logSelected(ctx, index, model)
			return resp, nil
		}
		lastErr = err
		logger.Warnf(ctx, "Chat model candidate %s failed: %v", model.GetModelID(), err)
		if !gateway.IsRetryableGatewayError(err) {
			return nil, err
		}
	}
	return nil, lastErr
}

func (c *failoverChat) ChatStream(ctx context.Context, messages []chat.Message, opts *chat.ChatOptions) (<-chan types.StreamResponse, error) {
	var lastErr error
	for index, model := range c.models {
		stream, err := model.ChatStream(ctx, messages, opts)
		if err == nil {
			c.logSelected(ctx, index, model)
			return stream, nil
		}
		lastErr = err
		logger.Warnf(ctx, "Streaming chat model candidate %s failed: %v", model.GetModelID(), err)
		if !gateway.IsRetryableGatewayError(err) {
			return nil, err
		}
	}
	return nil, lastErr
}

func (c *failoverChat) GetModelName() string {
	if len(c.models) == 0 {
		return ""
	}
	return c.models[0].GetModelName()
}

func (c *failoverChat) GetModelID() string {
	if len(c.models) == 0 {
		return c.primaryID
	}
	return c.models[0].GetModelID()
}

func (c *failoverChat) logSelected(ctx context.Context, index int, model chat.Chat) {
	if index == 0 || model == nil {
		return
	}
	logger.Warnf(ctx, "Chat model fallback selected: primary=%s selected=%s", c.primaryID, model.GetModelID())
	gateway.EmitEvent(ctx, gateway.Event{
		Type:  gateway.EventFallbackSelected,
		Key:   model.GetModelID(),
		Error: fmt.Sprintf("chat fallback selected: primary=%s selected=%s", c.primaryID, model.GetModelID()),
	})
}
