package chatpipeline

import (
	"context"
	"testing"

	"github.com/Tencent/WeKnora/internal/config"
	"github.com/Tencent/WeKnora/internal/models/chat"
	"github.com/Tencent/WeKnora/internal/types"
)

func TestApplyIntentPromptOverride_AgentOverrideWins(t *testing.T) {
	cm := &types.ChatManage{
		PipelineRequest: types.PipelineRequest{
			IntentPromptOverrides: map[string]string{"chitchat": "agent prompt"},
		},
		PipelineState: types.PipelineState{Intent: types.IntentChitchat},
	}
	global := map[string]string{"chitchat": "global prompt"}

	if !applyIntentPromptOverride(cm, global) {
		t.Fatal("expected applied=true")
	}
	if cm.SystemPromptOverride != "agent prompt" {
		t.Errorf("override: got %q, want %q", cm.SystemPromptOverride, "agent prompt")
	}
}

func TestApplyIntentPromptOverride_PreservesAgentWhitespace(t *testing.T) {
	// Agent-supplied prompts with surrounding whitespace must reach the model
	// verbatim; trim is only used for emptiness detection.
	raw := "  agent prompt with trailing newline\n"
	cm := &types.ChatManage{
		PipelineRequest: types.PipelineRequest{
			IntentPromptOverrides: map[string]string{"chitchat": raw},
		},
		PipelineState: types.PipelineState{Intent: types.IntentChitchat},
	}

	if !applyIntentPromptOverride(cm, nil) {
		t.Fatal("expected applied=true")
	}
	if cm.SystemPromptOverride != raw {
		t.Errorf("override: got %q, want %q", cm.SystemPromptOverride, raw)
	}
}

func TestApplyIntentPromptOverride_BlankAgentFallsBackToGlobal(t *testing.T) {
	cm := &types.ChatManage{
		PipelineRequest: types.PipelineRequest{
			IntentPromptOverrides: map[string]string{"chitchat": "   \n\t  "},
		},
		PipelineState: types.PipelineState{Intent: types.IntentChitchat},
	}
	global := map[string]string{"chitchat": "global prompt"}

	if !applyIntentPromptOverride(cm, global) {
		t.Fatal("expected applied=true")
	}
	if cm.SystemPromptOverride != "global prompt" {
		t.Errorf("override: got %q, want %q", cm.SystemPromptOverride, "global prompt")
	}
}

func TestApplyIntentPromptOverride_NoOverrideAndNoGlobal(t *testing.T) {
	cm := &types.ChatManage{
		PipelineState: types.PipelineState{Intent: types.IntentChitchat},
	}

	if applyIntentPromptOverride(cm, nil) {
		t.Fatal("expected applied=false")
	}
	if cm.SystemPromptOverride != "" {
		t.Errorf("override should remain empty, got %q", cm.SystemPromptOverride)
	}
}

func TestApplyIntentPromptOverride_GlobalOnly(t *testing.T) {
	cm := &types.ChatManage{
		PipelineState: types.PipelineState{Intent: types.IntentGreeting},
	}
	global := map[string]string{"greeting": "hi there"}

	if !applyIntentPromptOverride(cm, global) {
		t.Fatal("expected applied=true")
	}
	if cm.SystemPromptOverride != "hi there" {
		t.Errorf("override: got %q, want %q", cm.SystemPromptOverride, "hi there")
	}
}

func TestPluginQueryUnderstandFallsBackAcrossModelCandidates(t *testing.T) {
	plugin := &PluginQueryUnderstand{
		modelService: &fallbackModelService{
			models: map[string]chat.Chat{
				"rewrite":  &fallbackChatModel{modelID: "rewrite", fail: true},
				"fallback": &fallbackChatModel{modelID: "fallback", content: `{"rewrite_query":"备用模型改写","intent":"kb_search"}`},
			},
		},
		config: &config.Config{
			Conversation: &config.ConversationConfig{
				RewritePromptSystem: "system",
				RewritePromptUser:   "{{query}}",
			},
		},
	}
	cm := &types.ChatManage{
		PipelineRequest: types.PipelineRequest{
			SessionID:              "session-1",
			Query:                  "原始问题",
			EnableRewrite:          true,
			ChatModelID:            "primary",
			QueryUnderstandModelID: "rewrite",
			ChatModelFallbackIDs:   []string{"fallback"},
		},
	}
	err := plugin.OnEvent(context.Background(), types.QUERY_UNDERSTAND, cm, func() *PluginError { return nil })

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cm.RewriteQuery != "备用模型改写" {
		t.Fatalf("RewriteQuery = %q, want 备用模型改写", cm.RewriteQuery)
	}
	if cm.ChatModelID != "fallback" {
		t.Fatalf("ChatModelID = %q, want fallback", cm.ChatModelID)
	}
}
