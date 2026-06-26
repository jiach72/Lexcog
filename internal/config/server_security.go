package config

import (
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultServerShutdownTimeout   = 30 * time.Second
	defaultServerReadHeaderTimeout = 10 * time.Second
	defaultServerReadTimeout       = 10 * time.Minute
	defaultServerIdleTimeout       = 2 * time.Minute
)

var defaultCORSAllowedOrigins = []string{
	"http://localhost:5173",
	"http://127.0.0.1:5173",
	"https://lexcog.com",
	"https://www.lexcog.com",
}

// applyServerDefaults hardens the network-facing HTTP server defaults while
// preserving streaming endpoints by leaving WriteTimeout opt-in.
func applyServerDefaults(cfg *Config) {
	if cfg.Server == nil {
		cfg.Server = &ServerConfig{}
	}
	applyServerEnvOverrides(cfg.Server)
	effective := effectiveServerConfig(cfg.Server)
	cfg.Server = &effective
}

func applyServerEnvOverrides(server *ServerConfig) {
	if server == nil {
		return
	}

	if value := firstEnv("WEKNORA_SERVER_HOST", "SERVER_HOST"); value != "" {
		server.Host = value
	}
	if value := firstEnv("WEKNORA_SERVER_PORT", "SERVER_PORT"); value != "" {
		if n, err := strconv.Atoi(value); err == nil {
			server.Port = n
		}
	}
	if value := firstEnv("WEKNORA_SERVER_SHUTDOWN_TIMEOUT", "SERVER_SHUTDOWN_TIMEOUT"); value != "" {
		if d, ok := parsePositiveDuration(value); ok {
			server.ShutdownTimeout = d
		}
	}
	if value := firstEnv("WEKNORA_SERVER_READ_HEADER_TIMEOUT", "SERVER_READ_HEADER_TIMEOUT"); value != "" {
		if d, ok := parsePositiveDuration(value); ok {
			server.ReadHeaderTimeout = d
		}
	}
	if value := firstEnv("WEKNORA_SERVER_READ_TIMEOUT", "SERVER_READ_TIMEOUT"); value != "" {
		if d, ok := parseNonNegativeDuration(value); ok {
			server.ReadTimeout = d
		}
	}
	if value := firstEnv("WEKNORA_SERVER_WRITE_TIMEOUT", "SERVER_WRITE_TIMEOUT"); value != "" {
		if d, ok := parseNonNegativeDuration(value); ok {
			server.WriteTimeout = d
		}
	}
	if value := firstEnv("WEKNORA_SERVER_IDLE_TIMEOUT", "SERVER_IDLE_TIMEOUT"); value != "" {
		if d, ok := parsePositiveDuration(value); ok {
			server.IdleTimeout = d
		}
	}
	if value := firstEnv("WEKNORA_SERVER_MAX_HEADER_BYTES", "SERVER_MAX_HEADER_BYTES"); value != "" {
		if n, err := strconv.Atoi(value); err == nil && n > 0 {
			server.MaxHeaderBytes = n
		}
	}
	if value := firstEnv("WEKNORA_CORS_ALLOWED_ORIGINS", "SERVER_CORS_ALLOWED_ORIGINS"); value != "" {
		server.CORSAllowedOrigins = splitList(value)
	}
}

func firstEnv(keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return value
		}
	}
	return ""
}

func parsePositiveDuration(raw string) (time.Duration, bool) {
	d, ok := parseNonNegativeDuration(raw)
	return d, ok && d > 0
}

func parseNonNegativeDuration(raw string) (time.Duration, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		if seconds, convErr := strconv.Atoi(raw); convErr == nil {
			d = time.Duration(seconds) * time.Second
		} else {
			return 0, false
		}
	}
	if d < 0 {
		return 0, false
	}
	return d, true
}

func splitList(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\r' || r == '\t' || r == ' '
	})
	out := make([]string, 0, len(fields))
	seen := map[string]struct{}{}
	for _, field := range fields {
		value := strings.TrimSpace(field)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}

func effectiveServerConfig(server *ServerConfig) ServerConfig {
	var effective ServerConfig
	if server != nil {
		effective = *server
	}
	if effective.ShutdownTimeout <= 0 {
		effective.ShutdownTimeout = defaultServerShutdownTimeout
	}
	if effective.ReadHeaderTimeout <= 0 {
		effective.ReadHeaderTimeout = defaultServerReadHeaderTimeout
	}
	if effective.ReadTimeout <= 0 {
		effective.ReadTimeout = defaultServerReadTimeout
	}
	if effective.IdleTimeout <= 0 {
		effective.IdleTimeout = defaultServerIdleTimeout
	}
	if effective.MaxHeaderBytes <= 0 {
		effective.MaxHeaderBytes = http.DefaultMaxHeaderBytes
	}
	effective.CORSAllowedOrigins = normalizeCORSOrigins(effective.CORSAllowedOrigins)
	if len(effective.CORSAllowedOrigins) == 0 {
		effective.CORSAllowedOrigins = append([]string(nil), defaultCORSAllowedOrigins...)
	}
	return effective
}

func normalizeCORSOrigins(origins []string) []string {
	out := make([]string, 0, len(origins))
	seen := map[string]struct{}{}
	for _, origin := range origins {
		value := strings.TrimSpace(origin)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}

func NewHTTPServer(server *ServerConfig, handler http.Handler) *http.Server {
	effective := effectiveServerConfig(server)
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: effective.ReadHeaderTimeout,
		ReadTimeout:       effective.ReadTimeout,
		WriteTimeout:      effective.WriteTimeout,
		IdleTimeout:       effective.IdleTimeout,
		MaxHeaderBytes:    effective.MaxHeaderBytes,
	}
}

func CORSAllowedOrigins(server *ServerConfig) []string {
	effective := effectiveServerConfig(server)
	return append([]string(nil), effective.CORSAllowedOrigins...)
}

func CORSAllowCredentials(server *ServerConfig) bool {
	for _, origin := range CORSAllowedOrigins(server) {
		if origin == "*" {
			return false
		}
	}
	return true
}
