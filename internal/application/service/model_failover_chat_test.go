package service

import (
	"context"
	"errors"
	"testing"

	"github.com/Tencent/WeKnora/internal/models/chat"
	"github.com/Tencent/WeKnora/internal/types"
)

type failoverChatModelStub struct {
	modelID string
	err     error
}

func (m *failoverChatModelStub) Chat(context.Context, []chat.Message, *chat.ChatOptions) (*types.ChatResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &types.ChatResponse{Content: "answered by " + m.modelID}, nil
}

func (m *failoverChatModelStub) ChatStream(context.Context, []chat.Message, *chat.ChatOptions) (<-chan types.StreamResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	ch := make(chan types.StreamResponse, 1)
	ch <- types.StreamResponse{ResponseType: types.ResponseTypeAnswer, Content: "answered by " + m.modelID, Done: true}
	close(ch)
	return ch, nil
}

func (m *failoverChatModelStub) GetModelName() string { return m.modelID }
func (m *failoverChatModelStub) GetModelID() string   { return m.modelID }

func TestFailoverChatFallsBackOnRetryableGatewayError(t *testing.T) {
	model := newFailoverChat("primary", []chat.Chat{
		&failoverChatModelStub{modelID: "primary", err: errors.New("upstream status code: 503 service unavailable")},
		&failoverChatModelStub{modelID: "fallback"},
	})

	resp, err := model.Chat(context.Background(), nil, nil)
	if err != nil {
		t.Fatalf("Chat returned error: %v", err)
	}
	if resp == nil || resp.Content != "answered by fallback" {
		t.Fatalf("response = %+v, want fallback answer", resp)
	}
}

func TestFailoverChatStopsOnNonRetryableGatewayError(t *testing.T) {
	model := newFailoverChat("primary", []chat.Chat{
		&failoverChatModelStub{modelID: "primary", err: errors.New("API request failed with status 400: bad request")},
		&failoverChatModelStub{modelID: "fallback"},
	})

	resp, err := model.Chat(context.Background(), nil, nil)
	if err == nil {
		t.Fatal("expected non-retryable error")
	}
	if resp != nil {
		t.Fatalf("response = %+v, want nil", resp)
	}
	if !errors.Is(err, err) || err.Error() != "API request failed with status 400: bad request" {
		t.Fatalf("error = %v, want primary 400 error", err)
	}
}
