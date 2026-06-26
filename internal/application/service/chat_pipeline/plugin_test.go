package chatpipeline

import (
	"context"
	"errors"
	"testing"

	"github.com/Tencent/WeKnora/internal/models/chat"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

type fallbackChatModel struct {
	modelID string
	fail    bool
	err     error
	content string
}

func (m *fallbackChatModel) Chat(context.Context, []chat.Message, *chat.ChatOptions) (*types.ChatResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.fail {
		return nil, errors.New("upstream status code: 503 service unavailable")
	}
	content := m.content
	if content == "" {
		content = "answered by " + m.modelID
	}
	return &types.ChatResponse{Content: content}, nil
}
func (m *fallbackChatModel) ChatStream(context.Context, []chat.Message, *chat.ChatOptions) (<-chan types.StreamResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.fail {
		return nil, errors.New("upstream status code: 503 service unavailable")
	}
	ch := make(chan types.StreamResponse, 1)
	ch <- types.StreamResponse{ResponseType: types.ResponseTypeAnswer, Content: "answered by " + m.modelID, Done: true}
	close(ch)
	return ch, nil
}

func (m *fallbackChatModel) GetModelName() string { return m.modelID }
func (m *fallbackChatModel) GetModelID() string   { return m.modelID }

type fallbackModelService struct {
	interfaces.ModelService
	models map[string]chat.Chat
}

func (s *fallbackModelService) GetChatModel(_ context.Context, modelID string) (chat.Chat, error) {
	model, ok := s.models[modelID]
	if !ok {
		return nil, errors.New("missing model")
	}
	return model, nil
}

// --- IntoChatMessage tests ---

func TestIntoChatMessage_NoKBRetrieval(t *testing.T) {
	cm := &types.ChatManage{
		PipelineRequest: types.PipelineRequest{
			Query: "hello world",
		},
		PipelineState: types.PipelineState{
			Intent: types.IntentChitchat,
		},
	}
	plugin := &PluginIntoChatMessage{messageService: nil}
	nextCalled := false
	err := plugin.OnEvent(context.Background(), types.INTO_CHAT_MESSAGE, cm, func() *PluginError {
		nextCalled = true
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !nextCalled {
		t.Fatal("next() was not called")
	}
	if cm.UserContent != "hello world" {
		t.Errorf("UserContent: got %q, want %q", cm.UserContent, "hello world")
	}
}

func TestIntoChatMessage_WithMergeResults(t *testing.T) {
	cm := &types.ChatManage{
		PipelineRequest: types.PipelineRequest{
			Query: "test query",
			SummaryConfig: types.SummaryConfig{
				ContextTemplate: "Question: {{query}}\n\nReferences:\n{{contexts}}",
			},
		},
		PipelineState: types.PipelineState{
			MergeResult: []*types.SearchResult{
				{Content: "chunk A content"},
				{Content: "chunk B content"},
			},
		},
	}
	plugin := &PluginIntoChatMessage{messageService: nil}
	nextCalled := false
	err := plugin.OnEvent(context.Background(), types.INTO_CHAT_MESSAGE, cm, func() *PluginError {
		nextCalled = true
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !nextCalled {
		t.Fatal("next() was not called")
	}
	if cm.UserContent == "" {
		t.Fatal("expected UserContent to be populated")
	}
	if !contains(cm.UserContent, "test query") {
		t.Errorf("UserContent should contain query, got: %s", cm.UserContent)
	}
	if !contains(cm.UserContent, "chunk A content") {
		t.Errorf("UserContent should contain chunk A, got: %s", cm.UserContent)
	}
}

func TestIntoChatMessage_ImageDescriptionAppended(t *testing.T) {
	cm := &types.ChatManage{
		PipelineRequest: types.PipelineRequest{
			Query:                   "what is this?",
			ChatModelSupportsVision: false,
		},
		PipelineState: types.PipelineState{
			Intent:           types.IntentChitchat,
			ImageDescription: "a cat sitting on a mat",
		},
	}
	plugin := &PluginIntoChatMessage{messageService: nil}
	_ = plugin.OnEvent(context.Background(), types.INTO_CHAT_MESSAGE, cm, func() *PluginError {
		return nil
	})
	if !contains(cm.UserContent, "a cat sitting on a mat") {
		t.Errorf("UserContent should contain image description, got: %s", cm.UserContent)
	}
}

func TestPluginChatCompletionFallsBackToSecondaryModel(t *testing.T) {
	plugin := &PluginChatCompletion{
		modelService: &fallbackModelService{
			models: map[string]chat.Chat{
				"primary":  &fallbackChatModel{modelID: "primary", fail: true},
				"fallback": &fallbackChatModel{modelID: "fallback"},
			},
		},
	}
	cm := &types.ChatManage{
		PipelineRequest: types.PipelineRequest{
			Query:                "hello",
			ChatModelID:          "primary",
			ChatModelFallbackIDs: []string{"fallback"},
		},
		PipelineState: types.PipelineState{
			UserContent: "hello",
		},
	}
	nextCalled := false
	err := plugin.OnEvent(context.Background(), types.CHAT_COMPLETION, cm, func() *PluginError {
		nextCalled = true
		return nil
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !nextCalled {
		t.Fatal("next() was not called")
	}
	if cm.ChatModelID != "fallback" {
		t.Fatalf("ChatModelID = %q, want fallback", cm.ChatModelID)
	}
	if cm.ChatResponse == nil || cm.ChatResponse.Content != "answered by fallback" {
		t.Fatalf("ChatResponse = %+v, want fallback answer", cm.ChatResponse)
	}
}

func TestPluginChatCompletionDoesNotFallBackOnNonRetryablePrimaryError(t *testing.T) {
	plugin := &PluginChatCompletion{
		modelService: &fallbackModelService{
			models: map[string]chat.Chat{
				"primary":  &fallbackChatModel{modelID: "primary", err: errors.New("API request failed with status 400: bad request")},
				"fallback": &fallbackChatModel{modelID: "fallback"},
			},
		},
	}
	cm := &types.ChatManage{
		PipelineRequest: types.PipelineRequest{
			Query:                "hello",
			ChatModelID:          "primary",
			ChatModelFallbackIDs: []string{"fallback"},
		},
		PipelineState: types.PipelineState{
			UserContent: "hello",
		},
	}
	nextCalled := false
	err := plugin.OnEvent(context.Background(), types.CHAT_COMPLETION, cm, func() *PluginError {
		nextCalled = true
		return nil
	})

	if err == nil {
		t.Fatal("expected non-retryable primary error")
	}
	if nextCalled {
		t.Fatal("next() should not be called after non-retryable primary error")
	}
	if cm.ChatModelID != "primary" {
		t.Fatalf("ChatModelID = %q, want primary", cm.ChatModelID)
	}
	if cm.ChatResponse != nil {
		t.Fatalf("ChatResponse = %+v, want nil", cm.ChatResponse)
	}
}

func TestPluginChatCompletionFallsBackWhenPrimaryMissing(t *testing.T) {
	plugin := &PluginChatCompletion{
		modelService: &fallbackModelService{
			models: map[string]chat.Chat{
				"fallback": &fallbackChatModel{modelID: "fallback"},
			},
		},
	}
	cm := &types.ChatManage{
		PipelineRequest: types.PipelineRequest{
			Query:                "hello",
			ChatModelID:          "primary",
			ChatModelFallbackIDs: []string{"fallback"},
		},
		PipelineState: types.PipelineState{UserContent: "hello"},
	}
	err := plugin.OnEvent(context.Background(), types.CHAT_COMPLETION, cm, func() *PluginError { return nil })

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cm.ChatModelID != "fallback" {
		t.Fatalf("ChatModelID = %q, want fallback", cm.ChatModelID)
	}
}

// --- PipelineBuilder tests ---

func TestPipelineBuilder_Basic(t *testing.T) {
	pipeline := types.NewPipelineBuilder().
		Add(types.LOAD_HISTORY).
		Add(types.CHAT_COMPLETION_STREAM).
		Build()

	if len(pipeline) != 2 {
		t.Fatalf("expected 2 stages, got %d", len(pipeline))
	}
	if pipeline[0] != types.LOAD_HISTORY {
		t.Errorf("stage 0: got %v, want %v", pipeline[0], types.LOAD_HISTORY)
	}
}

func TestPipelineBuilder_AddIf(t *testing.T) {
	pipeline := types.NewPipelineBuilder().
		Add(types.LOAD_HISTORY).
		AddIf(false, types.QUERY_UNDERSTAND).
		AddIf(true, types.CHAT_COMPLETION_STREAM).
		Build()

	if len(pipeline) != 2 {
		t.Fatalf("expected 2 stages (QUERY_UNDERSTAND skipped), got %d", len(pipeline))
	}
	if pipeline[1] != types.CHAT_COMPLETION_STREAM {
		t.Errorf("stage 1: got %v, want %v", pipeline[1], types.CHAT_COMPLETION_STREAM)
	}
}

func TestPipelineBuilder_Empty(t *testing.T) {
	pipeline := types.NewPipelineBuilder().Build()
	if len(pipeline) != 0 {
		t.Fatalf("expected 0 stages, got %d", len(pipeline))
	}
}

// --- helpers ---

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsString(s, substr))
}

func containsString(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
