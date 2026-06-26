package file

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type ossMockResponse struct {
	method string
	path   string
	query  string
	status int
	code   string
}

func newMockOSSServer(t *testing.T, responses ...ossMockResponse) *httptest.Server {
	t.Helper()

	var mu sync.Mutex
	next := 0

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		if next >= len(responses) {
			t.Errorf("unexpected OSS request %s %s", r.Method, r.URL.String())
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		want := responses[next]
		next++
		if r.Method != want.method || r.URL.Path != want.path || r.URL.RawQuery != want.query {
			t.Errorf("OSS request %d = %s %s, want %s %s?%s",
				next, r.Method, r.URL.String(), want.method, want.path, want.query)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		if want.code != "" {
			writeOssError(w, want.status, want.code)
			return
		}
		w.WriteHeader(want.status)
	}))

	t.Cleanup(func() {
		mu.Lock()
		defer mu.Unlock()
		if next != len(responses) {
			t.Errorf("OSS mock received %d requests, want %d", next, len(responses))
		}
	})
	t.Cleanup(server.Close)

	return server
}

func writeOssError(w http.ResponseWriter, statusCode int, code string) {
	w.Header().Set("Content-Type", "application/xml")
	w.Header().Set("x-oss-request-id", "test-request-id")
	w.WriteHeader(statusCode)
	_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<Error>
  <Code>` + code + `</Code>
  <Message>` + code + `</Message>
  <RequestId>test-request-id</RequestId>
  <HostId>test.oss.aliyuncs.com</HostId>
</Error>`))
}

func TestParseOssFilePath(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantBucket  string
		wantKey     string
		wantErr     bool
		errContains string
	}{
		{
			name:       "valid path with nested key",
			input:      "oss://my-bucket/123/exports/abc123.csv",
			wantBucket: "my-bucket",
			wantKey:    "123/exports/abc123.csv",
		},
		{
			name:       "valid path with simple key",
			input:      "oss://test-bucket/key",
			wantBucket: "test-bucket",
			wantKey:    "key",
		},
		{
			name:       "valid path with deep nesting",
			input:      "oss://bucket/prefix/tenant/exports/uuid.png",
			wantBucket: "bucket",
			wantKey:    "prefix/tenant/exports/uuid.png",
		},
		{
			name:        "invalid scheme",
			input:       "s3://bucket/key",
			wantErr:     true,
			errContains: "invalid OSS file path",
		},
		{
			name:        "empty path",
			input:       "",
			wantErr:     true,
			errContains: "invalid OSS file path",
		},
		{
			name:        "bucket only no key",
			input:       "oss://bucket/",
			wantErr:     true,
			errContains: "invalid OSS file path",
		},
		{
			name:        "scheme only",
			input:       "oss://",
			wantErr:     true,
			errContains: "invalid OSS file path",
		},
		{
			name:        "no slash after bucket",
			input:       "oss://bucket",
			wantErr:     true,
			errContains: "invalid OSS file path",
		},
		{
			name:        "empty bucket name",
			input:       "oss:///some-key",
			wantErr:     true,
			errContains: "invalid OSS file path",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bucket, key, err := parseOssFilePath(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("parseOssFilePath(%q) expected error, got bucket=%q key=%q", tt.input, bucket, key)
				}
				if tt.errContains != "" && !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("parseOssFilePath(%q) error = %v, want containing %q", tt.input, err, tt.errContains)
				}
				return
			}
			if err != nil {
				t.Errorf("parseOssFilePath(%q) unexpected error: %v", tt.input, err)
				return
			}
			if bucket != tt.wantBucket {
				t.Errorf("parseOssFilePath(%q) bucket = %q, want %q", tt.input, bucket, tt.wantBucket)
			}
			if key != tt.wantKey {
				t.Errorf("parseOssFilePath(%q) key = %q, want %q", tt.input, key, tt.wantKey)
			}
		})
	}
}

func TestNewOSSClient(t *testing.T) {
	tests := []struct {
		name      string
		endpoint  string
		region    string
		accessKey string
		secretKey string
		wantErr   bool
	}{
		{
			name:      "valid parameters create client",
			endpoint:  "https://oss-cn-hangzhou.aliyuncs.com",
			region:    "cn-hangzhou",
			accessKey: "test-access-key",
			secretKey: "test-secret-key",
			wantErr:   false,
		},
		{
			name:      "custom endpoint",
			endpoint:  "https://custom-oss-endpoint.com",
			region:    "cn-shanghai",
			accessKey: "ak",
			secretKey: "sk",
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := newOSSClient(tt.endpoint, tt.region, tt.accessKey, tt.secretKey)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("newOSSClient() unexpected error: %v", err)
				return
			}
			if client == nil {
				t.Error("expected non-nil client")
			}
		})
	}
}

func TestCheckOssConnectivity_MissingBucket(t *testing.T) {
	server := newMockOSSServer(t,
		ossMockResponse{method: http.MethodGet, path: "/missing-bucket/", query: "acl", status: http.StatusNotFound, code: "NoSuchBucket"},
	)

	err := CheckOssConnectivity(context.Background(),
		server.URL,
		"cn-hangzhou",
		"test-access-key",
		"test-secret-key",
		"missing-bucket",
	)

	if err == nil {
		t.Error("CheckOssConnectivity with missing bucket should return an error")
	}
	if !strings.Contains(err.Error(), "does not exist or is not accessible") {
		t.Errorf("CheckOssConnectivity() error = %v, want missing bucket context", err)
	}
}

func TestOssEnsureBucket_CreatesMissingBucket(t *testing.T) {
	server := newMockOSSServer(t,
		ossMockResponse{method: http.MethodGet, path: "/test-bucket/", query: "acl", status: http.StatusNotFound, code: "NoSuchBucket"},
		ossMockResponse{method: http.MethodPut, path: "/test-bucket/", status: http.StatusOK},
	)

	client, err := newOSSClient(server.URL, "cn-hangzhou", "test-access-key", "test-secret-key")
	if err != nil {
		t.Fatalf("newOSSClient() error: %v", err)
	}

	if err := ossEnsureBucket(client, "test-bucket"); err != nil {
		t.Errorf("ossEnsureBucket() error = %v, want nil", err)
	}
}

func TestOssEnsureBucket_CreateFails(t *testing.T) {
	server := newMockOSSServer(t,
		ossMockResponse{method: http.MethodGet, path: "/test-bucket/", query: "acl", status: http.StatusNotFound, code: "NoSuchBucket"},
		ossMockResponse{method: http.MethodPut, path: "/test-bucket/", status: http.StatusForbidden, code: "AccessDenied"},
	)

	client, err := newOSSClient(server.URL, "cn-hangzhou", "test-access-key", "test-secret-key")
	if err != nil {
		t.Fatalf("newOSSClient() error: %v", err)
	}

	err = ossEnsureBucket(client, "test-bucket")
	if err == nil {
		t.Fatal("ossEnsureBucket() error = nil, want create error")
	}
	if !strings.Contains(err.Error(), "failed to create OSS bucket") {
		t.Errorf("ossEnsureBucket() error = %v, want create bucket context", err)
	}
}
