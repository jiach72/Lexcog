package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tencent/WeKnora/internal/config"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func TestBuildCORSConfigUsesAllowlistWithCredentials(t *testing.T) {
	cfg := &config.Config{Server: &config.ServerConfig{
		CORSAllowedOrigins: []string{"https://app.example.com"},
	}}

	got := buildCORSConfig(cfg)
	if len(got.AllowOrigins) != 1 || got.AllowOrigins[0] != "https://app.example.com" {
		t.Fatalf("AllowOrigins = %#v", got.AllowOrigins)
	}
	if !got.AllowCredentials {
		t.Fatalf("AllowCredentials = false, want true for explicit allowlist")
	}
}

func TestBuildCORSConfigWildcardDisablesCredentials(t *testing.T) {
	cfg := &config.Config{Server: &config.ServerConfig{
		CORSAllowedOrigins: []string{"*"},
	}}

	got := buildCORSConfig(cfg)
	if got.AllowCredentials {
		t.Fatalf("AllowCredentials = true with wildcard origin")
	}
}

func TestCORSPreflightRejectsUnknownOrigin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(cors.New(buildCORSConfig(&config.Config{Server: &config.ServerConfig{
		CORSAllowedOrigins: []string{"https://app.example.com"},
	}})))
	r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodOptions, "/ping", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	req.Header.Set("Access-Control-Request-Method", "GET")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", w.Code)
	}
}
