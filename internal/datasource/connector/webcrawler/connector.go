package webcrawler

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/PuerkitoBio/goquery"
	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/utils"
)

var _ datasource.Connector = (*Connector)(nil)

const (
	contentTypeMarkdown      = "text/markdown"
	defaultMaxPages          = 50
	maxPagesHardLimit        = 500
	defaultMaxBytesPerPage   = int64(1024 * 1024)
	maxBytesPerPageHardLimit = int64(10 * 1024 * 1024)
	defaultTimeoutSeconds    = 15
	maxTimeoutSeconds        = 120
)

// Connector syncs public web pages from explicit URL lists or XML sitemaps.
type Connector struct{}

func NewConnector() *Connector { return &Connector{} }

func (c *Connector) Type() string { return types.ConnectorTypeWebCrawler }

func (c *Connector) Validate(_ context.Context, config *types.DataSourceConfig) error {
	_, err := parseConfig(config)
	return err
}

func (c *Connector) ListResources(ctx context.Context, config *types.DataSourceConfig) ([]types.Resource, error) {
	cfg, err := parseConfig(config)
	if err != nil {
		return nil, err
	}
	refs, err := resolveConfiguredPages(ctx, cfg)
	if err != nil {
		return nil, err
	}
	resources := make([]types.Resource, 0, len(refs))
	for _, ref := range refs {
		resources = append(resources, types.Resource{
			ExternalID: ref.URL,
			Name:       displayNameForURL(ref.URL),
			Type:       "page",
			URL:        ref.URL,
			ModifiedAt: ref.LastMod,
			Metadata: map[string]interface{}{
				"host":   hostForMetadata(ref.URL),
				"source": ref.Source,
			},
		})
	}
	return resources, nil
}

func (c *Connector) FetchAll(ctx context.Context, config *types.DataSourceConfig, resourceIDs []string) ([]types.FetchedItem, error) {
	cfg, err := parseConfig(config)
	if err != nil {
		return nil, err
	}
	refs, err := resolvePagesForFetch(ctx, cfg, resourceIDs)
	if err != nil {
		return nil, err
	}
	return fetchPages(ctx, cfg, refs)
}

func (c *Connector) FetchIncremental(ctx context.Context, config *types.DataSourceConfig, cursor *types.SyncCursor) ([]types.FetchedItem, *types.SyncCursor, error) {
	cfg, err := parseConfig(config)
	if err != nil {
		return nil, nil, err
	}
	refs, err := resolvePagesForFetch(ctx, cfg, config.ResourceIDs)
	if err != nil {
		return nil, nil, err
	}

	prevHashes := cursorHashes(cursor)
	nextHashes := make(map[string]string, len(prevHashes)+len(refs))
	for url, hash := range prevHashes {
		nextHashes[url] = hash
	}

	fetched, err := fetchPages(ctx, cfg, refs)
	if err != nil {
		return nil, nil, err
	}
	changed := make([]types.FetchedItem, 0, len(fetched))
	for _, item := range fetched {
		hash := item.Metadata["content_sha256"]
		if hash != "" {
			nextHashes[item.URL] = hash
			if prevHashes[item.URL] == hash {
				continue
			}
		}
		changed = append(changed, item)
	}

	return changed, buildCursor(nextHashes), nil
}

type connectorConfig struct {
	URLs            []string
	SitemapURL      string
	AllowedHosts    []string
	MaxPages        int
	MaxBytesPerPage int64
	Timeout         time.Duration
}

type pageRef struct {
	URL     string
	LastMod time.Time
	Source  string
}

func parseConfig(config *types.DataSourceConfig) (*connectorConfig, error) {
	if config == nil || config.Type != types.ConnectorTypeWebCrawler {
		return nil, datasource.ErrInvalidConfig
	}
	settings := config.Settings
	urls, err := stringSliceSetting(settings["urls"])
	if err != nil {
		return nil, fmt.Errorf("%w: invalid urls", datasource.ErrInvalidConfig)
	}
	resourceURLs, err := stringSliceSetting(config.ResourceIDs)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid resource_ids", datasource.ErrInvalidConfig)
	}
	sitemapURL := stringSetting(settings["sitemap_url"])
	if len(urls) == 0 && sitemapURL == "" && len(resourceURLs) == 0 {
		return nil, fmt.Errorf("%w: urls or sitemap_url is required", datasource.ErrInvalidConfig)
	}

	allowedHosts, err := stringSliceSetting(settings["allowed_hosts"])
	if err != nil {
		return nil, fmt.Errorf("%w: invalid allowed_hosts", datasource.ErrInvalidConfig)
	}
	allowedHosts, err = normalizeHostPatterns(allowedHosts)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", datasource.ErrInvalidConfig, err)
	}

	cfg := &connectorConfig{
		MaxPages:        intSetting(settings["max_pages"], defaultMaxPages),
		MaxBytesPerPage: int64Setting(settings["max_bytes_per_page"], defaultMaxBytesPerPage),
		Timeout:         time.Duration(intSetting(settings["timeout_seconds"], defaultTimeoutSeconds)) * time.Second,
	}
	if cfg.MaxPages <= 0 {
		cfg.MaxPages = defaultMaxPages
	}
	if cfg.MaxPages > maxPagesHardLimit {
		cfg.MaxPages = maxPagesHardLimit
	}
	if cfg.MaxBytesPerPage <= 0 {
		cfg.MaxBytesPerPage = defaultMaxBytesPerPage
	}
	if cfg.MaxBytesPerPage > maxBytesPerPageHardLimit {
		cfg.MaxBytesPerPage = maxBytesPerPageHardLimit
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultTimeoutSeconds * time.Second
	}
	if cfg.Timeout > maxTimeoutSeconds*time.Second {
		cfg.Timeout = maxTimeoutSeconds * time.Second
	}

	seedURLs := append([]string{}, urls...)
	if sitemapURL != "" {
		seedURLs = append(seedURLs, sitemapURL)
	}
	seedURLs = append(seedURLs, resourceURLs...)
	if len(allowedHosts) == 0 {
		allowedHosts, err = hostsFromURLs(seedURLs)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", datasource.ErrInvalidConfig, err)
		}
	}
	if len(allowedHosts) == 0 {
		return nil, fmt.Errorf("%w: allowed_hosts could not be inferred", datasource.ErrInvalidConfig)
	}

	cfg.AllowedHosts = allowedHosts
	for _, raw := range urls {
		normalized, err := cfg.validatePageURL(raw)
		if err != nil {
			return nil, err
		}
		cfg.URLs = append(cfg.URLs, normalized)
	}
	if sitemapURL != "" {
		normalized, err := cfg.validatePageURL(sitemapURL)
		if err != nil {
			return nil, err
		}
		cfg.SitemapURL = normalized
	}
	for _, raw := range resourceURLs {
		if _, err := cfg.validatePageURL(raw); err != nil {
			return nil, err
		}
	}
	return cfg, nil
}

func resolvePagesForFetch(ctx context.Context, cfg *connectorConfig, resourceIDs []string) ([]pageRef, error) {
	if len(resourceIDs) > 0 {
		refs := make([]pageRef, 0, len(resourceIDs))
		for _, raw := range resourceIDs {
			normalized, err := cfg.validatePageURL(raw)
			if err != nil {
				return nil, err
			}
			refs = append(refs, pageRef{URL: normalized, Source: "resource"})
		}
		return limitPageRefs(dedupePageRefs(refs), cfg.MaxPages), nil
	}
	return resolveConfiguredPages(ctx, cfg)
}

func resolveConfiguredPages(ctx context.Context, cfg *connectorConfig) ([]pageRef, error) {
	refs := make([]pageRef, 0, len(cfg.URLs))
	for _, u := range cfg.URLs {
		refs = append(refs, pageRef{URL: u, Source: "urls"})
	}
	if cfg.SitemapURL != "" && len(refs) < cfg.MaxPages {
		sitemapRefs, err := fetchSitemapPages(ctx, cfg)
		if err != nil {
			return nil, err
		}
		refs = append(refs, sitemapRefs...)
	}
	return limitPageRefs(dedupePageRefs(refs), cfg.MaxPages), nil
}

func fetchPages(ctx context.Context, cfg *connectorConfig, refs []pageRef) ([]types.FetchedItem, error) {
	items := make([]types.FetchedItem, 0, len(refs))
	for _, ref := range refs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		item, err := fetchPage(ctx, cfg, ref)
		if err != nil {
			items = append(items, types.FetchedItem{
				ExternalID:       externalIDForURL(ref.URL),
				Title:            displayNameForURL(ref.URL),
				UpdatedAt:        ref.LastMod,
				SourceResourceID: ref.Source,
				Metadata: map[string]string{
					"channel":    types.ConnectorTypeWebCrawler,
					"error":      err.Error(),
					"host":       hostForMetadata(ref.URL),
					"source_url": ref.URL,
				},
			})
			continue
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].ExternalID < items[j].ExternalID
	})
	return items, nil
}

func fetchPage(ctx context.Context, cfg *connectorConfig, ref pageRef) (types.FetchedItem, error) {
	normalized, err := cfg.validatePageURL(ref.URL)
	if err != nil {
		return types.FetchedItem{}, err
	}
	resp, body, err := fetchURLBytes(ctx, cfg, normalized)
	if err != nil {
		return types.FetchedItem{}, err
	}

	contentType := strings.TrimSpace(resp.Header.Get("Content-Type"))
	if !isTextualContentType(contentType) {
		return types.FetchedItem{}, fmt.Errorf("unsupported content type %q", contentType)
	}

	title, text := extractContent(body, contentType)
	if title == "" {
		title = displayNameForURL(normalized)
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return types.FetchedItem{}, fmt.Errorf("page content is empty")
	}

	content := []byte("# " + title + "\n\n" + text + "\n")
	hash := sha256.Sum256(content)
	updatedAt := ref.LastMod
	if updatedAt.IsZero() {
		updatedAt = time.Now().UTC()
	}
	return types.FetchedItem{
		ExternalID:       externalIDForURL(normalized),
		Title:            title,
		Content:          content,
		ContentType:      contentTypeMarkdown,
		FileName:         fileNameForPage(title, normalized),
		URL:              normalized,
		UpdatedAt:        updatedAt,
		SourceResourceID: ref.Source,
		Metadata: map[string]string{
			"channel":        types.ConnectorTypeWebCrawler,
			"source_url":     normalized,
			"host":           hostForMetadata(normalized),
			"content_sha256": hex.EncodeToString(hash[:]),
			"http_status":    strconv.Itoa(resp.StatusCode),
			"content_type":   contentType,
		},
	}, nil
}

func fetchURLBytes(ctx context.Context, cfg *connectorConfig, rawURL string) (*http.Response, []byte, error) {
	client := newHTTPClient(cfg)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("User-Agent", "WeKnora-WebCrawler/1.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml,text/plain,text/markdown;q=0.9,*/*;q=0.1")
	req.Header.Set("Accept-Encoding", "identity")

	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("fetch failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp, nil, fmt.Errorf("HTTP %d %s", resp.StatusCode, resp.Status)
	}
	body, err := readLimited(resp.Body, cfg.MaxBytesPerPage)
	if err != nil {
		return resp, nil, err
	}
	return resp, body, nil
}

func newHTTPClient(cfg *connectorConfig) *http.Client {
	clientCfg := utils.DefaultSSRFSafeHTTPClientConfig()
	clientCfg.Timeout = cfg.Timeout
	client := utils.NewSSRFSafeHTTPClient(clientCfg)
	baseRedirectCheck := client.CheckRedirect
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if !cfg.hostAllowed(req.URL.Hostname()) {
			return fmt.Errorf("redirect target host %q is outside allowed_hosts", req.URL.Hostname())
		}
		if baseRedirectCheck != nil {
			return baseRedirectCheck(req, via)
		}
		return nil
	}
	return client
}

func readLimited(r io.Reader, maxBytes int64) ([]byte, error) {
	limited := io.LimitReader(r, maxBytes+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return nil, fmt.Errorf("read failed: %w", err)
	}
	if int64(len(body)) > maxBytes {
		return nil, fmt.Errorf("response body exceeds max_bytes_per_page")
	}
	return body, nil
}

func fetchSitemapPages(ctx context.Context, cfg *connectorConfig) ([]pageRef, error) {
	refs := make([]pageRef, 0)
	visited := make(map[string]bool)
	if err := collectSitemapPages(ctx, cfg, cfg.SitemapURL, visited, &refs); err != nil {
		return nil, err
	}
	return limitPageRefs(dedupePageRefs(refs), cfg.MaxPages), nil
}

func collectSitemapPages(ctx context.Context, cfg *connectorConfig, sitemapURL string, visited map[string]bool, refs *[]pageRef) error {
	if len(*refs) >= cfg.MaxPages {
		return nil
	}
	normalized, err := cfg.validatePageURL(sitemapURL)
	if err != nil {
		return err
	}
	if visited[normalized] {
		return nil
	}
	visited[normalized] = true

	resp, body, err := fetchURLBytes(ctx, cfg, normalized)
	if err != nil {
		return fmt.Errorf("fetch sitemap %s: %w", normalized, err)
	}
	contentType := strings.TrimSpace(resp.Header.Get("Content-Type"))
	if contentType != "" && !isSitemapContentType(contentType) {
		return fmt.Errorf("sitemap has unsupported content type %q", contentType)
	}

	var parsed sitemapDocument
	if err := xml.Unmarshal(body, &parsed); err != nil {
		return fmt.Errorf("parse sitemap %s: %w", normalized, err)
	}
	for _, entry := range parsed.URLs {
		if len(*refs) >= cfg.MaxPages {
			break
		}
		pageURL, err := cfg.validatePageURL(entry.Loc)
		if err != nil {
			continue
		}
		*refs = append(*refs, pageRef{
			URL:     pageURL,
			LastMod: parseSitemapTime(entry.LastMod),
			Source:  normalized,
		})
	}
	for _, child := range parsed.Sitemaps {
		if len(*refs) >= cfg.MaxPages {
			break
		}
		childURL, err := cfg.validatePageURL(child.Loc)
		if err != nil {
			continue
		}
		if err := collectSitemapPages(ctx, cfg, childURL, visited, refs); err != nil {
			return err
		}
	}
	return nil
}

type sitemapDocument struct {
	URLs     []sitemapURLEntry   `xml:"url"`
	Sitemaps []sitemapIndexEntry `xml:"sitemap"`
}

type sitemapURLEntry struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod"`
}

type sitemapIndexEntry struct {
	Loc string `xml:"loc"`
}

func (cfg *connectorConfig) validatePageURL(raw string) (string, error) {
	normalized, err := normalizePageURL(raw)
	if err != nil {
		return "", fmt.Errorf("%w: %v", datasource.ErrInvalidConfig, err)
	}
	parsed, _ := url.Parse(normalized)
	if !cfg.hostAllowed(parsed.Hostname()) {
		return "", fmt.Errorf("%w: host %q is outside allowed_hosts", datasource.ErrInvalidConfig, parsed.Hostname())
	}
	if err := utils.ValidateURLForSSRF(normalized); err != nil {
		return "", fmt.Errorf("%w: URL rejected: %v", datasource.ErrInvalidConfig, err)
	}
	return normalized, nil
}

func normalizePageURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("url is empty")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}
	u.Scheme = strings.ToLower(u.Scheme)
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("invalid scheme %q", u.Scheme)
	}
	if u.Hostname() == "" {
		return "", fmt.Errorf("URL has no hostname")
	}
	u.Host = strings.ToLower(u.Host)
	u.Fragment = ""
	if u.Path == "" {
		u.Path = "/"
	}
	return u.String(), nil
}

func (cfg *connectorConfig) hostAllowed(host string) bool {
	host = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	for _, pattern := range cfg.AllowedHosts {
		if strings.HasPrefix(pattern, "*.") {
			root := strings.TrimPrefix(pattern, "*.")
			if host == root || strings.HasSuffix(host, "."+root) {
				return true
			}
			continue
		}
		if host == pattern {
			return true
		}
	}
	return false
}

func normalizeHostPatterns(values []string) ([]string, error) {
	out := make([]string, 0, len(values))
	seen := make(map[string]bool)
	for _, value := range values {
		pattern, err := normalizeHostPattern(value)
		if err != nil {
			return nil, err
		}
		if pattern == "" || seen[pattern] {
			continue
		}
		seen[pattern] = true
		out = append(out, pattern)
	}
	return out, nil
}

func normalizeHostPattern(value string) (string, error) {
	value = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(value)), ".")
	if value == "" {
		return "", nil
	}
	if strings.Contains(value, "://") {
		u, err := url.Parse(value)
		if err != nil {
			return "", err
		}
		value = u.Hostname()
	}
	if strings.HasPrefix(value, "*.") {
		if len(value) <= 2 || strings.Contains(strings.TrimPrefix(value, "*."), "*") {
			return "", fmt.Errorf("invalid wildcard allowed_host %q", value)
		}
		return value, nil
	}
	if strings.Contains(value, "*") || strings.Contains(value, "/") {
		return "", fmt.Errorf("invalid allowed_host %q", value)
	}
	if host, _, err := net.SplitHostPort(value); err == nil {
		value = host
	}
	if value == "" {
		return "", nil
	}
	return value, nil
}

func hostsFromURLs(rawURLs []string) ([]string, error) {
	hosts := make([]string, 0, len(rawURLs))
	seen := make(map[string]bool)
	for _, raw := range rawURLs {
		normalized, err := normalizePageURL(raw)
		if err != nil {
			return nil, err
		}
		u, _ := url.Parse(normalized)
		host := strings.ToLower(u.Hostname())
		if host != "" && !seen[host] {
			seen[host] = true
			hosts = append(hosts, host)
		}
	}
	return hosts, nil
}

func stringSetting(v interface{}) string {
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

func stringSliceSetting(v interface{}) ([]string, error) {
	values := make([]string, 0)
	switch raw := v.(type) {
	case nil:
	case []string:
		values = append(values, raw...)
	case []interface{}:
		for _, item := range raw {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("expected string in slice")
			}
			values = append(values, s)
		}
	case string:
		values = splitListString(raw)
	default:
		return nil, fmt.Errorf("expected string or string slice")
	}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			out = append(out, value)
		}
	}
	return out, nil
}

func splitListString(value string) []string {
	parts := strings.FieldsFunc(value, func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r' || r == '\t'
	})
	if len(parts) == 0 && strings.TrimSpace(value) != "" {
		return []string{value}
	}
	return parts
}

func intSetting(v interface{}, fallback int) int {
	switch raw := v.(type) {
	case int:
		return raw
	case int64:
		return int(raw)
	case float64:
		return int(raw)
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(raw))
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

func dedupePageRefs(refs []pageRef) []pageRef {
	seen := make(map[string]bool, len(refs))
	out := make([]pageRef, 0, len(refs))
	for _, ref := range refs {
		if seen[ref.URL] {
			continue
		}
		seen[ref.URL] = true
		out = append(out, ref)
	}
	return out
}

func limitPageRefs(refs []pageRef, limit int) []pageRef {
	if limit <= 0 || len(refs) <= limit {
		return refs
	}
	return refs[:limit]
}

func isTextualContentType(contentType string) bool {
	if contentType == "" {
		return true
	}
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		mediaType = strings.ToLower(contentType)
	}
	mediaType = strings.ToLower(mediaType)
	return strings.HasPrefix(mediaType, "text/") ||
		mediaType == "application/xhtml+xml" ||
		mediaType == "application/xml" ||
		mediaType == "application/json"
}

func isSitemapContentType(contentType string) bool {
	if contentType == "" {
		return true
	}
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		mediaType = strings.ToLower(contentType)
	}
	mediaType = strings.ToLower(mediaType)
	return mediaType == "application/xml" ||
		mediaType == "text/xml" ||
		mediaType == "application/octet-stream" ||
		strings.HasSuffix(mediaType, "+xml")
}

func extractContent(body []byte, contentType string) (string, string) {
	mediaType, _, _ := mime.ParseMediaType(contentType)
	switch strings.ToLower(mediaType) {
	case "text/plain", "text/markdown", "application/json":
		text := normalizeTextWhitespace(string(body))
		return "", text
	default:
		return extractHTMLContent(string(body))
	}
}

func extractHTMLContent(html string) (string, string) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return "", normalizeTextWhitespace(stripTags(html))
	}
	doc.Find("script, style, nav, footer, header, iframe, noscript, svg, img").Remove()
	title := strings.TrimSpace(doc.Find("title").First().Text())
	if title == "" {
		title = strings.TrimSpace(doc.Find("h1").First().Text())
	}
	var sb strings.Builder
	doc.Find("body").Each(func(_ int, s *goquery.Selection) {
		sb.WriteString(s.Text())
	})
	if sb.Len() == 0 {
		sb.WriteString(doc.Text())
	}
	return normalizeTextWhitespace(title), normalizeTextWhitespace(sb.String())
}

func normalizeTextWhitespace(text string) string {
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.Join(strings.Fields(line), " ")
		if line != "" {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

func stripTags(s string) string {
	var sb strings.Builder
	inTag := false
	for _, r := range s {
		switch r {
		case '<':
			inTag = true
		case '>':
			inTag = false
		default:
			if !inTag {
				sb.WriteRune(r)
			}
		}
	}
	return sb.String()
}

func externalIDForURL(rawURL string) string {
	hash := sha256.Sum256([]byte(rawURL))
	return hex.EncodeToString(hash[:])
}

func displayNameForURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	if base := path.Base(u.Path); base != "." && base != "/" && base != "" {
		return base
	}
	return u.Hostname()
}

func fileNameForPage(title, rawURL string) string {
	name := sanitizeFileName(title)
	if name == "" {
		name = sanitizeFileName(displayNameForURL(rawURL))
	}
	if name == "" {
		name = "page-" + externalIDForURL(rawURL)[:12]
	}
	return name + ".md"
}

func sanitizeFileName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	replacer := strings.NewReplacer(
		"/", "_", "\\", "_", ":", "_", "*", "_",
		"?", "_", "\"", "_", "<", "_", ">", "_", "|", "_",
	)
	name = replacer.Replace(name)
	name = strings.Trim(name, ". ")
	const maxBytes = 160
	if len(name) > maxBytes {
		name = name[:maxBytes]
		for len(name) > 0 {
			r, size := utf8.DecodeLastRuneInString(name)
			if r != utf8.RuneError || size != 1 {
				break
			}
			name = name[:len(name)-1]
		}
	}
	return name
}

func hostForMetadata(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

func parseSitemapTime(value string) time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}
	}
	layouts := []string{
		time.RFC3339,
		"2006-01-02",
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.UTC()
		}
	}
	return time.Time{}
}

func cursorHashes(cursor *types.SyncCursor) map[string]string {
	if cursor == nil || cursor.ConnectorCursor == nil {
		return map[string]string{}
	}
	raw, ok := cursor.ConnectorCursor["page_hashes"].(map[string]interface{})
	if !ok {
		return map[string]string{}
	}
	out := make(map[string]string, len(raw))
	for url, value := range raw {
		if hash, ok := value.(string); ok && hash != "" {
			out[url] = hash
		}
	}
	return out
}

func buildCursor(hashes map[string]string) *types.SyncCursor {
	pageHashes := make(map[string]interface{}, len(hashes))
	for url, hash := range hashes {
		pageHashes[url] = hash
	}
	return &types.SyncCursor{
		LastSyncTime: time.Now().UTC(),
		ConnectorCursor: map[string]interface{}{
			"page_hashes": pageHashes,
		},
	}
}
