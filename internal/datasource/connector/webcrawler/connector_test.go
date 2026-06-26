package webcrawler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/utils"
)

func TestNormalizePageURL(t *testing.T) {
	tests := []struct {
		name       string
		raw        string
		want       string
		wantErrSub string
	}{
		{
			name: "normalizes scheme host fragment and empty path",
			raw:  " HTTP://Example.COM#section ",
			want: "http://example.com/",
		},
		{
			name:       "rejects empty url",
			raw:        " \t ",
			wantErrSub: "url is empty",
		},
		{
			name:       "rejects missing scheme",
			raw:        "example.com/page",
			wantErrSub: `invalid scheme ""`,
		},
		{
			name:       "rejects unsupported scheme",
			raw:        "ftp://example.com/file",
			wantErrSub: `invalid scheme "ftp"`,
		},
		{
			name:       "rejects missing host",
			raw:        "https:///page",
			wantErrSub: "URL has no hostname",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizePageURL(tt.raw)
			if tt.wantErrSub == "" {
				if err != nil {
					t.Fatalf("normalizePageURL(%q) error = %v, want nil", tt.raw, err)
				}
				if got != tt.want {
					t.Fatalf("normalizePageURL(%q) = %q, want %q", tt.raw, got, tt.want)
				}
				return
			}

			if err == nil {
				t.Fatalf("normalizePageURL(%q) error = nil, want containing %q", tt.raw, tt.wantErrSub)
			}
			if !strings.Contains(err.Error(), tt.wantErrSub) {
				t.Fatalf("normalizePageURL(%q) error = %q, want containing %q", tt.raw, err, tt.wantErrSub)
			}
		})
	}
}

func TestConnectorFetchAllReadsExplicitURLs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/policy":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(`<html><head><title>Contract Policy</title><script>ignore()</script></head><body><h1>Contract Policy</h1><p>Keep contracts auditable.</p></body></html>`))
		case "/guide":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Write([]byte("Plain guide for operators."))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	host := allowTestServerHost(t, server.URL)

	items, err := NewConnector().FetchAll(context.Background(), &types.DataSourceConfig{
		Type: types.ConnectorTypeWebCrawler,
		Settings: map[string]interface{}{
			"urls":               []string{server.URL + "/policy", server.URL + "/guide"},
			"allowed_hosts":      []string{host},
			"max_pages":          10,
			"max_bytes_per_page": 4096,
			"timeout_seconds":    5,
		},
	}, nil)

	if err != nil {
		t.Fatalf("FetchAll: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d: %+v", len(items), items)
	}
	foundPolicy := false
	for _, item := range items {
		if item.ExternalID == "" || item.FileName == "" || !strings.HasSuffix(item.FileName, ".md") {
			t.Fatalf("item should have stable id and markdown filename: %+v", item)
		}
		if item.ContentType != contentTypeMarkdown {
			t.Fatalf("unexpected content type: %s", item.ContentType)
		}
		if item.Metadata["channel"] != types.ConnectorTypeWebCrawler {
			t.Fatalf("missing channel metadata: %+v", item.Metadata)
		}
		if item.Metadata["content_sha256"] == "" {
			t.Fatalf("missing content hash metadata: %+v", item.Metadata)
		}
		body := string(item.Content)
		if strings.Contains(body, "ignore()") {
			t.Fatalf("script content should be stripped: %s", body)
		}
		if strings.Contains(body, "Keep contracts auditable.") {
			foundPolicy = true
		}
	}
	if !foundPolicy {
		t.Fatalf("expected policy page content, got %+v", items)
	}
}

func TestConnectorRejectsURLOutsideAllowedHosts(t *testing.T) {
	err := NewConnector().Validate(context.Background(), &types.DataSourceConfig{
		Type: types.ConnectorTypeWebCrawler,
		Settings: map[string]interface{}{
			"urls":          []string{"https://example.com/page"},
			"allowed_hosts": []string{"docs.example.org"},
		},
	})

	if err == nil {
		t.Fatalf("expected host outside allowed_hosts to be rejected")
	}
}

func TestConnectorRejectsUnsafeURL(t *testing.T) {
	utils.ResetSSRFWhitelistForTest()
	t.Cleanup(utils.ResetSSRFWhitelistForTest)

	err := NewConnector().Validate(context.Background(), &types.DataSourceConfig{
		Type: types.ConnectorTypeWebCrawler,
		Settings: map[string]interface{}{
			"urls":          []string{"http://127.0.0.1/internal"},
			"allowed_hosts": []string{"127.0.0.1"},
		},
	})

	if err == nil {
		t.Fatalf("expected loopback URL to be rejected without SSRF whitelist")
	}
}

func TestConnectorBlocksRedirectOutsideAllowedHosts(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://example.com/outside", http.StatusFound)
	}))
	defer server.Close()
	host := allowTestServerHost(t, server.URL)

	items, err := NewConnector().FetchAll(context.Background(), &types.DataSourceConfig{
		Type: types.ConnectorTypeWebCrawler,
		Settings: map[string]interface{}{
			"urls":          []string{server.URL},
			"allowed_hosts": []string{host},
		},
	}, nil)

	if err != nil {
		t.Fatalf("FetchAll: %v", err)
	}
	if len(items) != 1 || items[0].Metadata["error"] == "" || items[0].URL != "" {
		t.Fatalf("expected redirect failure item without URL import fallback, got %+v", items)
	}
}

func TestConnectorListResourcesExpandsSitemap(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sitemap.xml" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/xml")
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url><loc>` + server.URL + `/a</loc><lastmod>2026-06-01</lastmod></url>
  <url><loc>` + server.URL + `/b</loc></url>
</urlset>`))
	}))
	defer server.Close()
	host := allowTestServerHost(t, server.URL)

	resources, err := NewConnector().ListResources(context.Background(), &types.DataSourceConfig{
		Type: types.ConnectorTypeWebCrawler,
		Settings: map[string]interface{}{
			"sitemap_url":        server.URL + "/sitemap.xml",
			"allowed_hosts":      []string{host},
			"max_pages":          10,
			"max_bytes_per_page": 4096,
			"timeout_seconds":    5,
		},
	})

	if err != nil {
		t.Fatalf("ListResources: %v", err)
	}
	if len(resources) != 2 {
		t.Fatalf("expected 2 sitemap resources, got %d: %+v", len(resources), resources)
	}
	names := map[string]bool{}
	for _, resource := range resources {
		names[resource.Name] = true
		if resource.Type != "page" || resource.ExternalID == "" || resource.URL == "" {
			t.Fatalf("unexpected resource: %+v", resource)
		}
	}
	if !names["a"] || !names["b"] {
		t.Fatalf("unexpected sitemap resource names: %+v", names)
	}
}

func TestConnectorFetchIncrementalSkipsUnchangedPages(t *testing.T) {
	var pageText atomic.Value
	pageText.Store("Version one")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<html><head><title>Ops Guide</title></head><body><p>` + pageText.Load().(string) + `</p></body></html>`))
	}))
	defer server.Close()
	host := allowTestServerHost(t, server.URL)

	cfg := &types.DataSourceConfig{
		Type: types.ConnectorTypeWebCrawler,
		Settings: map[string]interface{}{
			"urls":               []string{server.URL},
			"allowed_hosts":      []string{host},
			"max_pages":          10,
			"max_bytes_per_page": 4096,
			"timeout_seconds":    5,
		},
	}
	first, cursor, err := NewConnector().FetchIncremental(context.Background(), cfg, nil)
	if err != nil {
		t.Fatalf("first FetchIncremental: %v", err)
	}
	if len(first) != 1 || cursor == nil {
		t.Fatalf("expected first incremental sync to return one item and cursor, got items=%+v cursor=%+v", first, cursor)
	}

	second, cursor, err := NewConnector().FetchIncremental(context.Background(), cfg, cursor)
	if err != nil {
		t.Fatalf("second FetchIncremental: %v", err)
	}
	if len(second) != 0 {
		t.Fatalf("expected unchanged page to be skipped, got %+v", second)
	}

	pageText.Store("Version two")
	third, _, err := NewConnector().FetchIncremental(context.Background(), cfg, cursor)
	if err != nil {
		t.Fatalf("third FetchIncremental: %v", err)
	}
	if len(third) != 1 || !strings.Contains(string(third[0].Content), "Version two") {
		t.Fatalf("expected changed page to be returned, got %+v", third)
	}
}

func allowTestServerHost(t *testing.T, rawURL string) string {
	t.Helper()
	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("parse test server URL: %v", err)
	}
	host := parsed.Hostname()
	utils.ResetSSRFWhitelistForTest()
	utils.SetSSRFWhitelistFromRaw(host)
	t.Cleanup(utils.ResetSSRFWhitelistForTest)
	return host
}
