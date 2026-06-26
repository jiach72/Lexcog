package config

import (
	"net/http"
	"slices"
	"testing"
	"time"
)

func TestEffectiveServerConfigUsesSecureDefaults(t *testing.T) {
	got := effectiveServerConfig(&ServerConfig{})

	if got.ShutdownTimeout != 30*time.Second {
		t.Fatalf("ShutdownTimeout = %v", got.ShutdownTimeout)
	}
	if got.ReadHeaderTimeout != 10*time.Second {
		t.Fatalf("ReadHeaderTimeout = %v", got.ReadHeaderTimeout)
	}
	if got.ReadTimeout != 10*time.Minute {
		t.Fatalf("ReadTimeout = %v", got.ReadTimeout)
	}
	if got.WriteTimeout != 0 {
		t.Fatalf("WriteTimeout = %v, want streaming-safe zero", got.WriteTimeout)
	}
	if got.IdleTimeout != 2*time.Minute {
		t.Fatalf("IdleTimeout = %v", got.IdleTimeout)
	}
	if got.MaxHeaderBytes != http.DefaultMaxHeaderBytes {
		t.Fatalf("MaxHeaderBytes = %d", got.MaxHeaderBytes)
	}
	if !slices.Contains(got.CORSAllowedOrigins, "https://lexcog.com") {
		t.Fatalf("default CORS origins missing lexcog.com: %#v", got.CORSAllowedOrigins)
	}
}

func TestApplyServerDefaultsHonorsEnvOverrides(t *testing.T) {
	t.Setenv("WEKNORA_SERVER_READ_HEADER_TIMEOUT", "3s")
	t.Setenv("WEKNORA_SERVER_READ_TIMEOUT", "120")
	t.Setenv("WEKNORA_SERVER_WRITE_TIMEOUT", "45s")
	t.Setenv("WEKNORA_SERVER_IDLE_TIMEOUT", "90s")
	t.Setenv("WEKNORA_SERVER_MAX_HEADER_BYTES", "32768")
	t.Setenv("WEKNORA_CORS_ALLOWED_ORIGINS", "https://app.example.com, http://localhost:5173")

	cfg := &Config{Server: &ServerConfig{Port: 8080}}
	applyServerDefaults(cfg)

	if cfg.Server.ReadHeaderTimeout != 3*time.Second {
		t.Fatalf("ReadHeaderTimeout = %v", cfg.Server.ReadHeaderTimeout)
	}
	if cfg.Server.ReadTimeout != 120*time.Second {
		t.Fatalf("ReadTimeout = %v", cfg.Server.ReadTimeout)
	}
	if cfg.Server.WriteTimeout != 45*time.Second {
		t.Fatalf("WriteTimeout = %v", cfg.Server.WriteTimeout)
	}
	if cfg.Server.IdleTimeout != 90*time.Second {
		t.Fatalf("IdleTimeout = %v", cfg.Server.IdleTimeout)
	}
	if cfg.Server.MaxHeaderBytes != 32768 {
		t.Fatalf("MaxHeaderBytes = %d", cfg.Server.MaxHeaderBytes)
	}
	wantOrigins := []string{"https://app.example.com", "http://localhost:5173"}
	if !slices.Equal(cfg.Server.CORSAllowedOrigins, wantOrigins) {
		t.Fatalf("CORSAllowedOrigins = %#v, want %#v", cfg.Server.CORSAllowedOrigins, wantOrigins)
	}
}

func TestApplyServerDefaultsHonorsListenEnvOverrides(t *testing.T) {
	t.Setenv("WEKNORA_SERVER_HOST", "127.0.0.1")
	t.Setenv("WEKNORA_SERVER_PORT", "18080")

	cfg := &Config{Server: &ServerConfig{
		Host: "0.0.0.0",
		Port: 8080,
	}}
	applyServerDefaults(cfg)

	if cfg.Server.Host != "127.0.0.1" {
		t.Fatalf("Host = %q, want 127.0.0.1", cfg.Server.Host)
	}
	if cfg.Server.Port != 18080 {
		t.Fatalf("Port = %d, want 18080", cfg.Server.Port)
	}
}

func TestNewHTTPServerAppliesHeaderLimits(t *testing.T) {
	server := NewHTTPServer(&ServerConfig{
		ReadHeaderTimeout: 2 * time.Second,
		MaxHeaderBytes:    2048,
	}, nil)

	if server.ReadHeaderTimeout != 2*time.Second {
		t.Fatalf("ReadHeaderTimeout = %v", server.ReadHeaderTimeout)
	}
	if server.MaxHeaderBytes != 2048 {
		t.Fatalf("MaxHeaderBytes = %d", server.MaxHeaderBytes)
	}
}
