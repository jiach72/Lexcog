package filesystem

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
)

func TestConnectorFetchAllReadsAllowedFiles(t *testing.T) {
	root := tempFixtureDir(t)
	writeFile(t, filepath.Join(root, "policy.md"), []byte("# policy"))
	writeFile(t, filepath.Join(root, "skip.tmp"), []byte("ignore"))
	writeFile(t, filepath.Join(root, "nested", "guide.txt"), []byte("guide"))

	conn := NewConnector()
	items, err := conn.FetchAll(context.Background(), configForRoot(root), nil)

	if err != nil {
		t.Fatalf("FetchAll: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 filtered items, got %d: %+v", len(items), items)
	}
	names := map[string]bool{}
	for _, item := range items {
		names[item.FileName] = true
		if item.ContentType == "" || len(item.Content) == 0 {
			t.Fatalf("item should include content and content type: %+v", item)
		}
		if item.Metadata["channel"] != types.ConnectorTypeFileSystem {
			t.Fatalf("missing channel metadata: %+v", item.Metadata)
		}
	}
	if !names["policy.md"] || !names["guide.txt"] || names["skip.tmp"] {
		t.Fatalf("unexpected files: %+v", names)
	}
}

func TestConnectorRejectsRootOutsideAllowlist(t *testing.T) {
	root := tempFixtureDir(t)
	other := tempFixtureDir(t)

	err := NewConnector().Validate(context.Background(), &types.DataSourceConfig{
		Type: types.ConnectorTypeFileSystem,
		Settings: map[string]interface{}{
			"root_path":     other,
			"allowed_roots": []string{root},
		},
	})

	if err == nil {
		t.Fatalf("expected root outside allowed_roots to be rejected")
	}
}

func TestConnectorFetchAllRejectsResourceOutsideRoot(t *testing.T) {
	root := tempFixtureDir(t)
	other := tempFixtureDir(t)
	writeFile(t, filepath.Join(root, "policy.md"), []byte("# policy"))
	outsidePath := filepath.Join(other, "secret.md")
	writeFile(t, outsidePath, []byte("secret"))

	_, err := NewConnector().FetchAll(context.Background(), configForRoot(root), []string{outsidePath})

	if err == nil {
		t.Fatalf("expected resource outside root_path to be rejected")
	}
}

func TestConnectorFetchAllSkipsSymlinkEscapingRoot(t *testing.T) {
	root := tempFixtureDir(t)
	outside := tempFixtureDir(t)
	writeFile(t, filepath.Join(root, "policy.md"), []byte("# policy"))
	writeFile(t, filepath.Join(outside, "secret.md"), []byte("secret"))

	linkPath := filepath.Join(root, "secret-link.md")
	if err := os.Symlink(filepath.Join(outside, "secret.md"), linkPath); err != nil {
		t.Skipf("symlink unavailable in this environment: %v", err)
	}

	items, err := NewConnector().FetchAll(context.Background(), configForRoot(root), nil)

	if err != nil {
		t.Fatalf("FetchAll: %v", err)
	}
	if len(items) != 1 || items[0].FileName != "policy.md" {
		t.Fatalf("expected only regular in-root file, got %+v", items)
	}
	for _, item := range items {
		if string(item.Content) == "secret" || item.FileName == "secret-link.md" {
			t.Fatalf("symlink target outside root should not be ingested: %+v", item)
		}
	}
}

func TestConnectorFetchIncrementalUsesCursorTime(t *testing.T) {
	root := tempFixtureDir(t)
	oldPath := filepath.Join(root, "old.md")
	newPath := filepath.Join(root, "new.md")
	writeFile(t, oldPath, []byte("old"))
	writeFile(t, newPath, []byte("new"))

	cutoff := time.Now().Add(-1 * time.Hour).UTC()
	oldTime := cutoff.Add(-1 * time.Hour)
	newTime := cutoff.Add(1 * time.Minute)
	if err := os.Chtimes(oldPath, oldTime, oldTime); err != nil {
		t.Fatalf("chtimes old: %v", err)
	}
	if err := os.Chtimes(newPath, newTime, newTime); err != nil {
		t.Fatalf("chtimes new: %v", err)
	}

	items, cursor, err := NewConnector().FetchIncremental(
		context.Background(),
		configForRoot(root),
		&types.SyncCursor{LastSyncTime: cutoff},
	)

	if err != nil {
		t.Fatalf("FetchIncremental: %v", err)
	}
	if cursor == nil || cursor.LastSyncTime.IsZero() {
		t.Fatalf("expected next cursor, got %+v", cursor)
	}
	if len(items) != 1 || items[0].FileName != "new.md" {
		t.Fatalf("expected only new.md, got %+v", items)
	}
}

func TestResolveExistingCleanPathFallsBackWhenWindowsEvalSymlinksIsDenied(t *testing.T) {
	root := tempFixtureDir(t)
	resolved, err := resolveExistingCleanPath(root)
	if err != nil {
		t.Fatalf("resolveExistingCleanPath: %v", err)
	}
	if resolved != filepath.Clean(root) {
		t.Fatalf("resolved = %q, want %q", resolved, filepath.Clean(root))
	}
}
func tempFixtureDir(t *testing.T) string {
	t.Helper()
	root, err := os.MkdirTemp(".", ".filesystem-test-*")
	if err != nil {
		t.Fatalf("mkdir temp fixture dir: %v", err)
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		_ = os.RemoveAll(root)
		t.Fatalf("abs temp fixture dir: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(abs) })
	return abs
}
func configForRoot(root string) *types.DataSourceConfig {
	return &types.DataSourceConfig{
		Type: types.ConnectorTypeFileSystem,
		Settings: map[string]interface{}{
			"root_path":           root,
			"allowed_roots":       []string{root},
			"include_extensions":  []string{".md", ".txt"},
			"recursive":           true,
			"max_file_size_bytes": 1024 * 1024,
		},
	}
}

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
}
