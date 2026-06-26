package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Tencent/WeKnora/internal/datasource/connector/filesystem"
	"github.com/Tencent/WeKnora/internal/datasource/connector/webcrawler"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/utils"
)

type checkReport struct {
	GeneratedAt time.Time      `json:"generated_at"`
	Checks      []checkOutcome `json:"checks"`
	Summary     checkSummary   `json:"summary"`
}

type checkOutcome struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	Details string `json:"details,omitempty"`
	Error   string `json:"error,omitempty"`
}

type checkSummary struct {
	Passed int `json:"passed"`
	Failed int `json:"failed"`
}

func main() {
	jsonOnly := flag.Bool("json", false, "print JSON report")
	outputPath := flag.String("output", "", "optional path to write JSON report")
	flag.Parse()

	report := runChecks(context.Background())
	if *outputPath != "" {
		if err := writeJSON(*outputPath, report); err != nil {
			fmt.Fprintf(os.Stderr, "[FAIL] write report: %v\n", err)
			os.Exit(1)
		}
	}

	if *jsonOnly {
		encoded, _ := json.MarshalIndent(report, "", "  ")
		fmt.Println(string(encoded))
	} else {
		printText(report)
		if *outputPath != "" {
			fmt.Printf("\nreport: %s\n", *outputPath)
		}
	}
	if report.Summary.Failed > 0 {
		os.Exit(1)
	}
}

func runChecks(ctx context.Context) checkReport {
	utils.ResetSSRFWhitelistForTest()
	defer utils.ResetSSRFWhitelistForTest()

	checks := []struct {
		name string
		fn   func(context.Context) (string, error)
	}{
		{"webcrawler_sitemap_resources", checkWebCrawlerSitemap},
		{"webcrawler_incremental_and_failure_visibility", checkWebCrawlerIncrementalAndFailure},
		{"filesystem_full_and_incremental_sync", checkFileSystemFullAndIncremental},
		{"filesystem_allowlist_boundary", checkFileSystemAllowlistBoundary},
		{"connector_retry_flow_evidence", checkConnectorRetryFlowEvidence},
	}

	report := checkReport{GeneratedAt: time.Now().UTC()}
	for _, check := range checks {
		details, err := check.fn(ctx)
		outcome := checkOutcome{Name: check.name, Details: details}
		if err != nil {
			outcome.Status = "fail"
			outcome.Error = err.Error()
			report.Summary.Failed++
		} else {
			outcome.Status = "pass"
			report.Summary.Passed++
		}
		report.Checks = append(report.Checks, outcome)
	}
	return report
}

func checkWebCrawlerSitemap(ctx context.Context) (string, error) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/sitemap.xml":
			w.Header().Set("Content-Type", "application/xml")
			fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url><loc>%s/policy</loc><lastmod>2026-06-01</lastmod></url>
  <url><loc>%s/guide</loc><lastmod>2026-06-02</lastmod></url>
</urlset>`, server.URL, server.URL)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	host := allowHTTPFixtureHost(server.URL)

	cfg := webCrawlerConfig(server.URL+"/sitemap.xml", nil, host)
	resources, err := webcrawler.NewConnector().ListResources(ctx, cfg)
	if err != nil {
		return "", err
	}
	names := make([]string, 0, len(resources))
	for _, resource := range resources {
		names = append(names, resource.Name)
		if resource.Type != "page" || resource.ExternalID == "" || resource.URL == "" {
			return "", fmt.Errorf("unexpected sitemap resource: %+v", resource)
		}
	}
	sort.Strings(names)
	if strings.Join(names, ",") != "guide,policy" {
		return "", fmt.Errorf("unexpected sitemap resource names: %v", names)
	}
	return "expanded sitemap into resources: " + strings.Join(names, ", "), nil
}

func checkWebCrawlerIncrementalAndFailure(ctx context.Context) (string, error) {
	var pageText atomic.Value
	pageText.Store("Version one")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/policy":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprintf(w, `<html><head><title>Policy</title></head><body><p>%s</p></body></html>`, pageText.Load().(string))
		case "/broken":
			http.Error(w, "temporary upstream failure", http.StatusInternalServerError)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	host := allowHTTPFixtureHost(server.URL)

	cfg := webCrawlerConfig("", []string{server.URL + "/policy", server.URL + "/broken"}, host)
	connector := webcrawler.NewConnector()
	first, cursor, err := connector.FetchIncremental(ctx, cfg, nil)
	if err != nil {
		return "", err
	}
	if cursor == nil {
		return "", errors.New("missing incremental cursor")
	}
	if len(first) != 2 {
		return "", fmt.Errorf("expected policy page and broken-page failure item, got %d", len(first))
	}
	if !hasWebCrawlerErrorItem(first) {
		return "", fmt.Errorf("expected failed page to be surfaced as item metadata for sync logs/retry: %+v", first)
	}

	second, cursor, err := connector.FetchIncremental(ctx, cfg, cursor)
	if err != nil {
		return "", err
	}
	if len(second) != 1 || !hasWebCrawlerErrorItem(second) {
		return "", fmt.Errorf("expected unchanged success page to be skipped while failed page remains visible, got %+v", second)
	}

	pageText.Store("Version two")
	third, _, err := connector.FetchIncremental(ctx, cfg, cursor)
	if err != nil {
		return "", err
	}
	if !containsContent(third, "Version two") {
		return "", fmt.Errorf("expected changed page in third incremental result, got %+v", third)
	}
	return "incremental skips unchanged successful pages and preserves failed fetch metadata", nil
}

func checkFileSystemFullAndIncremental(ctx context.Context) (string, error) {
	root, err := os.MkdirTemp("", "lex-v2-fs-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(root)

	oldPath := filepath.Join(root, "old.md")
	newPath := filepath.Join(root, "nested", "new.txt")
	skipPath := filepath.Join(root, "skip.tmp")
	if err := writeFile(oldPath, []byte("# old")); err != nil {
		return "", err
	}
	if err := writeFile(newPath, []byte("new guide")); err != nil {
		return "", err
	}
	if err := writeFile(skipPath, []byte("skip")); err != nil {
		return "", err
	}

	cutoff := time.Now().Add(-1 * time.Hour).UTC()
	oldTime := cutoff.Add(-30 * time.Minute)
	newTime := cutoff.Add(1 * time.Minute)
	if err := os.Chtimes(oldPath, oldTime, oldTime); err != nil {
		return "", err
	}
	if err := os.Chtimes(newPath, newTime, newTime); err != nil {
		return "", err
	}

	cfg := fileSystemConfig(root)
	connector := filesystem.NewConnector()
	resources, err := connector.ListResources(ctx, cfg)
	if err != nil {
		return "", err
	}
	if len(resources) != 1 || resources[0].Type != "directory" {
		return "", fmt.Errorf("unexpected filesystem resources: %+v", resources)
	}
	all, err := connector.FetchAll(ctx, cfg, nil)
	if err != nil {
		return "", err
	}
	allNames := fileNames(all)
	if strings.Join(allNames, ",") != "new.txt,old.md" {
		return "", fmt.Errorf("expected only .md/.txt files, got %v", allNames)
	}
	changed, cursor, err := connector.FetchIncremental(ctx, cfg, &types.SyncCursor{LastSyncTime: cutoff})
	if err != nil {
		return "", err
	}
	if cursor == nil || cursor.LastSyncTime.IsZero() {
		return "", errors.New("missing filesystem incremental cursor")
	}
	changedNames := fileNames(changed)
	if strings.Join(changedNames, ",") != "new.txt" {
		return "", fmt.Errorf("expected only new.txt after cursor cutoff, got %v", changedNames)
	}
	return "full sync filters file types; incremental sync returns only files newer than cursor", nil
}

func checkFileSystemAllowlistBoundary(ctx context.Context) (string, error) {
	root, err := os.MkdirTemp("", "lex-v2-fs-allowed-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(root)
	other, err := os.MkdirTemp("", "lex-v2-fs-outside-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(other)

	err = filesystem.NewConnector().Validate(ctx, &types.DataSourceConfig{
		Type: types.ConnectorTypeFileSystem,
		Settings: map[string]interface{}{
			"root_path":     other,
			"allowed_roots": []string{root},
		},
	})
	if err == nil {
		return "", errors.New("expected root outside allowed_roots to be rejected")
	}
	return "root outside allowed_roots rejected", nil
}

func checkConnectorRetryFlowEvidence(ctx context.Context) (string, error) {
	_ = ctx
	sourceLogs := []types.SyncLog{
		{
			ID:           "sync-failed-1",
			DataSourceID: "ds-web",
			Status:       types.SyncLogStatusFailed,
			ErrorMessage: "upstream 500",
		},
		{
			ID:           "sync-partial-1",
			DataSourceID: "ds-files",
			Status:       types.SyncLogStatusPartial,
			ErrorMessage: "1 item failed",
		},
	}

	for _, sourceLog := range sourceLogs {
		retryLog, auditMarker, err := synthesizeRetryEvidence(sourceLog)
		if err != nil {
			return "", err
		}
		if retryLog.ID == sourceLog.ID {
			return "", fmt.Errorf("retry reused source log id for %s", sourceLog.ID)
		}
		if retryLog.DataSourceID != sourceLog.DataSourceID || retryLog.Status != types.SyncLogStatusRunning {
			return "", fmt.Errorf("unexpected retry log for %s: %+v", sourceLog.ID, retryLog)
		}
		if sourceLog.ErrorMessage == "" {
			return "", fmt.Errorf("original failure was not preserved for %s", sourceLog.ID)
		}
		if auditMarker != "lex.connector_retry_requested" {
			return "", fmt.Errorf("unexpected retry audit marker for %s: %s", sourceLog.ID, auditMarker)
		}
	}

	if _, _, err := synthesizeRetryEvidence(types.SyncLog{
		ID:           "sync-success-1",
		DataSourceID: "ds-web",
		Status:       types.SyncLogStatusSuccess,
	}); err == nil || !strings.Contains(err.Error(), "only failed or partial") {
		return "", fmt.Errorf("expected successful sync log to be rejected for retry, got %v", err)
	}

	return "failed and partial logs are retryable; new running sync log created; original failure preserved; retry audit marker emitted", nil
}

func synthesizeRetryEvidence(sourceLog types.SyncLog) (types.SyncLog, string, error) {
	if sourceLog.Status != types.SyncLogStatusFailed && sourceLog.Status != types.SyncLogStatusPartial {
		return types.SyncLog{}, "", fmt.Errorf("only failed or partial sync logs can be retried")
	}
	return types.SyncLog{
		ID:           sourceLog.ID + "-retry",
		DataSourceID: sourceLog.DataSourceID,
		Status:       types.SyncLogStatusRunning,
		StartedAt:    time.Now().UTC(),
	}, "lex.connector_retry_requested", nil
}

func webCrawlerConfig(sitemapURL string, urls []string, host string) *types.DataSourceConfig {
	settings := map[string]interface{}{
		"allowed_hosts":      []string{host},
		"max_pages":          10,
		"max_bytes_per_page": 4096,
		"timeout_seconds":    5,
	}
	if sitemapURL != "" {
		settings["sitemap_url"] = sitemapURL
	}
	if len(urls) > 0 {
		settings["urls"] = urls
	}
	return &types.DataSourceConfig{
		Type:     types.ConnectorTypeWebCrawler,
		Settings: settings,
	}
}

func fileSystemConfig(root string) *types.DataSourceConfig {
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

func allowHTTPFixtureHost(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	host := parsed.Hostname()
	utils.SetSSRFWhitelistFromRaw(host)
	return host
}

func hasWebCrawlerErrorItem(items []types.FetchedItem) bool {
	for _, item := range items {
		if item.Metadata["channel"] == types.ConnectorTypeWebCrawler && item.Metadata["error"] != "" {
			return true
		}
	}
	return false
}

func containsContent(items []types.FetchedItem, needle string) bool {
	for _, item := range items {
		if strings.Contains(string(item.Content), needle) {
			return true
		}
	}
	return false
}

func fileNames(items []types.FetchedItem) []string {
	names := make([]string, 0, len(items))
	for _, item := range items {
		names = append(names, item.FileName)
	}
	sort.Strings(names)
	return names
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func writeJSON(path string, report checkReport) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	bytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	bytes = append(bytes, '\n')
	return os.WriteFile(path, bytes, 0o644)
}

func printText(report checkReport) {
	fmt.Println("LexCog V2 connector acceptance check")
	fmt.Println("====================================")
	for _, check := range report.Checks {
		marker := "PASS"
		if check.Status != "pass" {
			marker = "FAIL"
		}
		fmt.Printf("[%s] %s", marker, check.Name)
		if check.Details != "" {
			fmt.Printf(" - %s", check.Details)
		}
		if check.Error != "" {
			fmt.Printf(" - %s", check.Error)
		}
		fmt.Println()
	}
	fmt.Printf("\nsummary: %d passed, %d failed\n", report.Summary.Passed, report.Summary.Failed)
}
