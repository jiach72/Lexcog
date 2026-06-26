package datasource

import (
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
)

func TestFeishuMetadataDoesNotAdvertiseWebhook(t *testing.T) {
	meta := ConnectorMetadataRegistry[types.ConnectorTypeFeishu]

	for _, capability := range meta.Capabilities {
		if capability == "webhook" {
			t.Fatalf("Feishu connector should not advertise webhook until webhook sync is implemented")
		}
	}
}

func TestV2WebAndFileConnectorsAdvertiseProductizedCapabilities(t *testing.T) {
	web := ConnectorMetadataRegistry[types.ConnectorTypeWebCrawler]
	if web.Type != types.ConnectorTypeWebCrawler || web.Priority != 8 {
		t.Fatalf("unexpected web crawler metadata: %+v", web)
	}
	for _, capability := range []string{"full_sync", "incremental", "retry", "sitemap", "url_list"} {
		if !hasCapability(web.Capabilities, capability) {
			t.Fatalf("web crawler missing %s: %+v", capability, web.Capabilities)
		}
	}

	files := ConnectorMetadataRegistry[types.ConnectorTypeFileSystem]
	if files.Type != types.ConnectorTypeFileSystem || files.AuthType != "path_allowlist" {
		t.Fatalf("unexpected file system metadata: %+v", files)
	}
	for _, capability := range []string{"full_sync", "incremental", "retry", "deletion_sync"} {
		if !hasCapability(files.Capabilities, capability) {
			t.Fatalf("file system connector missing %s: %+v", capability, files.Capabilities)
		}
	}
}

func hasCapability(capabilities []string, want string) bool {
	for _, capability := range capabilities {
		if capability == want {
			return true
		}
	}
	return false
}
