package skills

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// TestExampleSkillsIntegration covers the loader's progressive-disclosure flow
// with a local fixture skill instead of depending on optional examples/.
func TestExampleSkillsIntegration(t *testing.T) {
	skillsDir := createIntegrationSkillFixture(t)

	// Create loader
	loader := NewLoader([]string{skillsDir})

	// Discover skills
	metadata, err := loader.DiscoverSkills()
	if err != nil {
		t.Fatalf("Failed to discover skills: %v", err)
	}
	if len(metadata) != 1 {
		t.Fatalf("Discovered %d skills, want 1", len(metadata))
	}

	t.Logf("Discovered %d fixture skills:", len(metadata))
	for _, m := range metadata {
		t.Logf("  - %s: %s", m.Name, truncate(m.Description, 60))
	}

	// Test loading the pdf-processing skill
	pdfSkill, err := loader.LoadSkillInstructions("pdf-processing")
	if err != nil {
		t.Fatalf("Failed to load pdf-processing skill: %v", err)
	}

	// Verify metadata
	if pdfSkill.Name != "pdf-processing" {
		t.Errorf("Expected name 'pdf-processing', got '%s'", pdfSkill.Name)
	}

	if pdfSkill.Instructions == "" {
		t.Error("Expected instructions to be non-empty")
	}

	t.Logf("PDF Processing skill instructions length: %d characters", len(pdfSkill.Instructions))

	// Test loading additional file (FORMS.md)
	formsFile, err := loader.LoadSkillFile("pdf-processing", "FORMS.md")
	if err != nil {
		t.Fatalf("Failed to load FORMS.md: %v", err)
	}

	if formsFile.Content == "" {
		t.Error("Expected FORMS.md content to be non-empty")
	}

	t.Logf("FORMS.md content length: %d characters", len(formsFile.Content))

	// Test loading script
	scriptFile, err := loader.LoadSkillFile("pdf-processing", "scripts/analyze_form.py")
	if err != nil {
		t.Fatalf("Failed to load analyze_form.py: %v", err)
	}

	if !scriptFile.IsScript {
		t.Error("analyze_form.py should be marked as script")
	}

	t.Logf("analyze_form.py content length: %d characters", len(scriptFile.Content))

	// Test list files
	files, err := loader.ListSkillFiles("pdf-processing")
	if err != nil {
		t.Fatalf("Failed to list skill files: %v", err)
	}

	t.Logf("Files in pdf-processing skill:")
	for _, f := range files {
		t.Logf("  - %s (script: %v)", f, IsScript(f))
	}
}

// TestManagerWithExampleSkills tests the Manager with a fixture skill.
func TestManagerWithExampleSkills(t *testing.T) {
	skillsDir := createIntegrationSkillFixture(t)

	// Create manager
	config := &ManagerConfig{
		SkillDirs:     []string{skillsDir},
		AllowedSkills: []string{}, // Allow all
		Enabled:       true,
	}

	manager := NewManager(config, nil)

	// Initialize
	ctx := context.Background()
	if err := manager.Initialize(ctx); err != nil {
		t.Fatalf("Failed to initialize manager: %v", err)
	}

	// Get metadata for system prompt
	metadata := manager.GetAllMetadata()
	if len(metadata) != 1 {
		t.Fatalf("Manager discovered %d skills, want 1", len(metadata))
	}

	t.Logf("Manager discovered %d skills for system prompt injection", len(metadata))

	// Simulate what the agent would do:
	// 1. First, get metadata (Level 1 - already in system prompt)
	for _, m := range metadata {
		t.Logf("Level 1 (metadata): %s - %s", m.Name, truncate(m.Description, 50))
	}

	// 2. When user request matches, load full skill instructions (Level 2)
	skill, err := manager.LoadSkill(ctx, "pdf-processing")
	if err != nil {
		t.Fatalf("Failed to load skill: %v", err)
	}

	t.Logf("Level 2 (instructions): Loaded %d characters of instructions", len(skill.Instructions))

	// 3. If skill references additional files, read them (Level 3)
	formsContent, err := manager.ReadSkillFile(ctx, "pdf-processing", "FORMS.md")
	if err != nil {
		t.Fatalf("Failed to read skill file: %v", err)
	}

	t.Logf("Level 3 (resources): Loaded FORMS.md with %d characters", len(formsContent))

	// Test GetSkillInfo
	info, err := manager.GetSkillInfo(ctx, "pdf-processing")
	if err != nil {
		t.Fatalf("Failed to get skill info: %v", err)
	}

	t.Logf("Skill info: name=%s, files=%d", info.Name, len(info.Files))
}

func createIntegrationSkillFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	skillDir := filepath.Join(root, "pdf-processing")
	scriptsDir := filepath.Join(skillDir, "scripts")
	if err := os.MkdirAll(scriptsDir, 0755); err != nil {
		t.Fatalf("Failed to create fixture skill directory: %v", err)
	}

	files := map[string]string{
		filepath.Join(skillDir, "SKILL.md"): `---
name: pdf-processing
description: Process PDF files and extract structured form data.
---

# PDF Processing

Use FORMS.md for form extraction rules and scripts/analyze_form.py for scripted analysis.
`,
		filepath.Join(skillDir, "FORMS.md"): `# Forms

Extract field labels, values, and confidence metadata.
`,
		filepath.Join(scriptsDir, "analyze_form.py"): `print("analyze form")
`,
	}

	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to write fixture file %s: %v", path, err)
		}
	}

	return root
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
