package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadPromptTemplates_UserFacingIdentityUsesLexCog(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "prompt_templates")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatalf("mkdir prompt_templates: %v", err)
	}

	for _, name := range []string{
		"system_prompt.yaml",
		"agent_system_prompt.yaml",
		"intent_prompts.yaml",
		"fallback.yaml",
	} {
		src, err := os.ReadFile(filepath.Join("..", "..", "config", "prompt_templates", name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if err := os.WriteFile(filepath.Join(target, name), src, 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	pt, err := loadPromptTemplates(dir)
	if err != nil {
		t.Fatalf("loadPromptTemplates: %v", err)
	}
	if pt == nil {
		t.Fatal("loadPromptTemplates returned nil")
	}

	for _, tmpl := range append(append(append(pt.SystemPrompt, pt.AgentSystemPrompt...), pt.IntentPrompts...), pt.Fallback...) {
		if !strings.Contains(tmpl.Content, "You are ") && !strings.Contains(tmpl.Content, "You are the ") {
			continue
		}
		if !strings.Contains(tmpl.Content, "LexCog") {
			t.Fatalf("template %q still does not mention LexCog: %q", tmpl.ID, tmpl.Content)
		}
		if strings.Contains(tmpl.Content, "WeKnora") || strings.Contains(tmpl.Content, "Tencent") || strings.Contains(tmpl.Content, "腾讯") {
			t.Fatalf("template %q still mentions legacy brand text: %q", tmpl.ID, tmpl.Content)
		}
	}
}
