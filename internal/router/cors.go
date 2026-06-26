package router

import (
	"time"

	"github.com/Tencent/WeKnora/internal/config"
	"github.com/gin-contrib/cors"
)

func buildCORSConfig(cfg *config.Config) cors.Config {
	var server *config.ServerConfig
	if cfg != nil {
		server = cfg.Server
	}
	return cors.Config{
		AllowOrigins: config.CORSAllowedOrigins(server),
		AllowMethods: []string{
			"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS",
		},
		AllowHeaders: []string{
			"Origin", "Content-Type", "Accept", "Authorization",
			"X-API-Key", "X-Request-ID", "X-Tenant-ID",
		},
		ExposeHeaders: []string{
			"Content-Length", "X-Request-ID",
		},
		AllowCredentials: config.CORSAllowCredentials(server),
		MaxAge:           12 * time.Hour,
	}
}
