package filesystem

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"mime"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
)

var _ datasource.Connector = (*Connector)(nil)

const defaultMaxFileSizeBytes int64 = 50 * 1024 * 1024

// Connector syncs files from a server-side directory. It is intentionally
// allowlist-first: callers must configure at least one allowed root.
type Connector struct{}

func NewConnector() *Connector { return &Connector{} }

func (c *Connector) Type() string { return types.ConnectorTypeFileSystem }

func (c *Connector) Validate(_ context.Context, config *types.DataSourceConfig) error {
	cfg, err := parseConfig(config)
	if err != nil {
		return err
	}
	info, err := os.Stat(cfg.RootPath)
	if err != nil {
		return fmt.Errorf("file_system root not accessible: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("file_system root_path must be a directory")
	}
	return nil
}

func (c *Connector) ListResources(ctx context.Context, config *types.DataSourceConfig) ([]types.Resource, error) {
	cfg, err := parseConfig(config)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	info, err := os.Stat(cfg.RootPath)
	if err != nil {
		return nil, fmt.Errorf("stat root: %w", err)
	}
	return []types.Resource{{
		ExternalID:  cfg.RootPath,
		Name:        filepath.Base(cfg.RootPath),
		Type:        "directory",
		URL:         "file://" + filepath.ToSlash(cfg.RootPath),
		ModifiedAt:  info.ModTime(),
		HasChildren: true,
		Metadata: map[string]interface{}{
			"recursive": cfg.Recursive,
		},
	}}, nil
}

func (c *Connector) FetchAll(ctx context.Context, config *types.DataSourceConfig, resourceIDs []string) ([]types.FetchedItem, error) {
	cfg, err := parseConfig(config)
	if err != nil {
		return nil, err
	}
	roots, err := cfg.resolveRoots(resourceIDs)
	if err != nil {
		return nil, err
	}
	return fetchRoots(ctx, cfg, roots, time.Time{})
}

func (c *Connector) FetchIncremental(ctx context.Context, config *types.DataSourceConfig, cursor *types.SyncCursor) ([]types.FetchedItem, *types.SyncCursor, error) {
	cfg, err := parseConfig(config)
	if err != nil {
		return nil, nil, err
	}
	since := time.Time{}
	if cursor != nil {
		since = cursor.LastSyncTime
	}
	items, err := fetchRoots(ctx, cfg, []string{cfg.RootPath}, since)
	if err != nil {
		return nil, nil, err
	}
	return items, &types.SyncCursor{LastSyncTime: time.Now().UTC()}, nil
}

type connectorConfig struct {
	RootPath         string
	AllowedRoots     []string
	IncludeExts      map[string]struct{}
	Recursive        bool
	MaxFileSizeBytes int64
}

func parseConfig(config *types.DataSourceConfig) (*connectorConfig, error) {
	if config == nil || config.Type != types.ConnectorTypeFileSystem {
		return nil, datasource.ErrInvalidConfig
	}
	settings := config.Settings
	root, err := cleanAbsString(settings["root_path"])
	if err != nil || root == "" {
		return nil, fmt.Errorf("%w: file_system root_path is required", datasource.ErrInvalidConfig)
	}
	root, err = resolveExistingCleanPath(root)
	if err != nil {
		return nil, fmt.Errorf("%w: file_system root_path is not accessible", datasource.ErrInvalidConfig)
	}
	allowed, err := cleanAbsStringSlice(settings["allowed_roots"])
	if err != nil {
		return nil, fmt.Errorf("%w: invalid allowed_roots", datasource.ErrInvalidConfig)
	}
	if len(allowed) == 0 {
		return nil, fmt.Errorf("%w: allowed_roots is required", datasource.ErrInvalidConfig)
	}
	allowed, err = resolveExistingCleanPaths(allowed)
	if err != nil {
		return nil, fmt.Errorf("%w: allowed_roots must be accessible", datasource.ErrInvalidConfig)
	}
	if !pathWithinAllowedRoots(root, allowed) {
		return nil, fmt.Errorf("%w: root_path is outside allowed_roots", datasource.ErrInvalidConfig)
	}
	cfg := &connectorConfig{
		RootPath:         root,
		AllowedRoots:     allowed,
		IncludeExts:      normalizeExtensions(settings["include_extensions"]),
		Recursive:        boolSetting(settings["recursive"], true),
		MaxFileSizeBytes: int64Setting(settings["max_file_size_bytes"], defaultMaxFileSizeBytes),
	}
	if cfg.MaxFileSizeBytes <= 0 {
		cfg.MaxFileSizeBytes = defaultMaxFileSizeBytes
	}
	return cfg, nil
}

func cleanAbsString(v interface{}) (string, error) {
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("expected string")
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	abs, err := filepath.Abs(s)
	if err != nil {
		return "", err
	}
	return filepath.Clean(abs), nil
}

func cleanAbsStringSlice(v interface{}) ([]string, error) {
	values := make([]string, 0)
	switch raw := v.(type) {
	case []string:
		for _, item := range raw {
			values = append(values, item)
		}
	case []interface{}:
		for _, item := range raw {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("expected string in slice")
			}
			values = append(values, s)
		}
	default:
		return nil, fmt.Errorf("expected string slice")
	}
	out := make([]string, 0, len(values))
	for _, value := range values {
		abs, err := cleanAbsString(value)
		if err != nil {
			return nil, err
		}
		if abs != "" {
			out = append(out, abs)
		}
	}
	return out, nil
}

func resolveExistingCleanPaths(paths []string) ([]string, error) {
	out := make([]string, 0, len(paths))
	for _, path := range paths {
		resolved, err := resolveExistingCleanPath(path)
		if err != nil {
			return nil, err
		}
		out = append(out, resolved)
	}
	return out, nil
}

func resolveExistingCleanPath(path string) (string, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		if fallback, fallbackErr := cleanExistingPathWithoutSymlink(path, err); fallbackErr == nil {
			return fallback, nil
		}
		return "", err
	}
	abs, err := filepath.Abs(resolved)
	if err != nil {
		return "", err
	}
	return filepath.Clean(abs), nil
}

func cleanExistingPathWithoutSymlink(path string, evalErr error) (string, error) {
	if runtime.GOOS != "windows" || !strings.Contains(strings.ToLower(evalErr.Error()), "access is denied") {
		return "", evalErr
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	abs = filepath.Clean(abs)
	if err := ensureNoSymlinkInPath(abs); err != nil {
		return "", err
	}
	if _, err := os.Stat(abs); err != nil {
		return "", err
	}
	return abs, nil
}

func ensureNoSymlinkInPath(path string) error {
	clean := filepath.Clean(path)
	volume := filepath.VolumeName(clean)
	remaining := strings.TrimPrefix(clean, volume)
	remaining = strings.Trim(remaining, string(os.PathSeparator))

	current := string(os.PathSeparator)
	if volume != "" {
		current = volume + string(os.PathSeparator)
	}
	for _, part := range strings.Split(remaining, string(os.PathSeparator)) {
		if part == "" {
			continue
		}
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("path contains symlink: %s", current)
		}
	}
	return nil
}

func pathWithinAllowedRoots(path string, roots []string) bool {
	for _, root := range roots {
		if path == root {
			return true
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			continue
		}
		if rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}

func normalizeExtensions(v interface{}) map[string]struct{} {
	result := make(map[string]struct{})
	var values []string
	switch raw := v.(type) {
	case []string:
		values = raw
	case []interface{}:
		for _, item := range raw {
			if s, ok := item.(string); ok {
				values = append(values, s)
			}
		}
	case string:
		values = strings.Split(raw, ",")
	}
	for _, value := range values {
		ext := strings.ToLower(strings.TrimSpace(value))
		if ext == "" {
			continue
		}
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		result[ext] = struct{}{}
	}
	return result
}

func boolSetting(v interface{}, fallback bool) bool {
	if v == nil {
		return fallback
	}
	switch raw := v.(type) {
	case bool:
		return raw
	case string:
		parsed, err := strconv.ParseBool(strings.TrimSpace(raw))
		if err == nil {
			return parsed
		}
	}
	return fallback
}

func int64Setting(v interface{}, fallback int64) int64 {
	switch raw := v.(type) {
	case int:
		return int64(raw)
	case int64:
		return raw
	case float64:
		return int64(raw)
	case string:
		parsed, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if err == nil {
			return parsed
		}
	}
	return fallback
}

func (c *connectorConfig) resolveRoots(resourceIDs []string) ([]string, error) {
	if len(resourceIDs) == 0 {
		return []string{c.RootPath}, nil
	}
	roots := make([]string, 0, len(resourceIDs))
	for _, resourceID := range resourceIDs {
		abs, err := cleanAbsString(resourceID)
		if err != nil {
			return nil, err
		}
		if abs == "" {
			continue
		}
		abs, err = resolveExistingCleanPath(abs)
		if err != nil {
			return nil, err
		}
		if !pathWithinAllowedRoots(abs, []string{c.RootPath}) {
			return nil, fmt.Errorf("%w: resource is outside root_path", datasource.ErrInvalidConfig)
		}
		roots = append(roots, abs)
	}
	if len(roots) == 0 {
		return []string{c.RootPath}, nil
	}
	return roots, nil
}

func fetchRoots(ctx context.Context, cfg *connectorConfig, roots []string, since time.Time) ([]types.FetchedItem, error) {
	items := make([]types.FetchedItem, 0)
	for _, root := range roots {
		if err := walkRoot(ctx, cfg, root, since, &items); err != nil {
			return nil, err
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].ExternalID < items[j].ExternalID
	})
	return items, nil
}

func walkRoot(ctx context.Context, cfg *connectorConfig, root string, since time.Time, items *[]types.FetchedItem) error {
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if walkErr != nil {
			return walkErr
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		if entry.IsDir() {
			if path != root && !cfg.Recursive {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		resolvedPath, err := resolveExistingCleanPath(path)
		if err != nil {
			return err
		}
		if !pathWithinAllowedRoots(resolvedPath, []string{cfg.RootPath}) {
			return fmt.Errorf("%w: file resolved outside root_path", datasource.ErrInvalidConfig)
		}
		if !since.IsZero() && !info.ModTime().After(since) {
			return nil
		}
		if info.Size() > cfg.MaxFileSizeBytes {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if len(cfg.IncludeExts) > 0 {
			if _, ok := cfg.IncludeExts[ext]; !ok {
				return nil
			}
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(cfg.RootPath, path)
		rel = filepath.ToSlash(rel)
		hash := sha256.Sum256([]byte(filepath.ToSlash(path)))
		*items = append(*items, types.FetchedItem{
			ExternalID:       hex.EncodeToString(hash[:]),
			Title:            strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)),
			Content:          content,
			ContentType:      contentType(path),
			FileName:         filepath.Base(path),
			UpdatedAt:        info.ModTime().UTC(),
			SourceResourceID: cfg.RootPath,
			Metadata: map[string]string{
				"channel":       types.ConnectorTypeFileSystem,
				"relative_path": rel,
				"absolute_path": filepath.ToSlash(path),
				"size_bytes":    strconv.FormatInt(info.Size(), 10),
			},
		})
		return nil
	})
}

func contentType(path string) string {
	if mt := mime.TypeByExtension(strings.ToLower(filepath.Ext(path))); mt != "" {
		return mt
	}
	return "application/octet-stream"
}
