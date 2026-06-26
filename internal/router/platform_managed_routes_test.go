package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tencent/WeKnora/internal/config"
	"github.com/Tencent/WeKnora/internal/handler"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/gin-gonic/gin"
)

func withTenantAuthContext(isSystemAdmin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		ctx = context.WithValue(ctx, types.UserIDContextKey, "user-1")
		ctx = context.WithValue(ctx, types.TenantIDContextKey, uint64(1))
		ctx = context.WithValue(ctx, types.TenantRoleContextKey, types.TenantRoleOwner)
		ctx = context.WithValue(ctx, types.SystemAdminContextKey, isSystemAdmin)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func TestPlatformManagedRoutesRequireSystemAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name             string
		path             string
		mount            func(*gin.RouterGroup, *rbacGuards)
		method           string
		skipSystemAdmin  bool
		systemAdminNotes string
	}{
		{
			name:   "web search provider catalog",
			method: http.MethodGet,
			path:   "/api/v1/web-search/providers",
			mount: func(v1 *gin.RouterGroup, guards *rbacGuards) {
				RegisterWebSearchRoutes(v1, handler.NewWebSearchHandler(), guards)
			},
		},
		{
			name:   "knowledge base initialization config",
			method: http.MethodGet,
			path:   "/api/v1/initialization/config/kb-1",
			mount: func(v1 *gin.RouterGroup, guards *rbacGuards) {
				RegisterInitializationRoutes(v1, &handler.InitializationHandler{}, guards)
			},
			skipSystemAdmin:  true,
			systemAdminNotes: "real initialization handler needs service dependencies; tenant-owner rejection proves the route is SystemAdmin-gated",
		},
		{
			name:   "knowledge base initialization write",
			method: http.MethodPost,
			path:   "/api/v1/initialization/initialize/kb-1",
			mount: func(v1 *gin.RouterGroup, guards *rbacGuards) {
				RegisterInitializationRoutes(v1, &handler.InitializationHandler{}, guards)
			},
			skipSystemAdmin:  true,
			systemAdminNotes: "real initialization handler needs service dependencies; tenant-owner rejection proves the route is SystemAdmin-gated",
		},
		{
			name:   "knowledge base initialization config write",
			method: http.MethodPut,
			path:   "/api/v1/initialization/config/kb-1",
			mount: func(v1 *gin.RouterGroup, guards *rbacGuards) {
				RegisterInitializationRoutes(v1, &handler.InitializationHandler{}, guards)
			},
			skipSystemAdmin:  true,
			systemAdminNotes: "real initialization handler needs service dependencies; tenant-owner rejection proves the route is SystemAdmin-gated",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name+" rejects tenant owner", func(t *testing.T) {
			r := gin.New()
			r.Use(withTenantAuthContext(false))
			v1 := r.Group("/api/v1")
			tc.mount(v1, newRBACGuards(&config.Config{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil))

			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			if w.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want %d", w.Code, http.StatusForbidden)
			}
		})

		t.Run(tc.name+" allows system admin through the guard", func(t *testing.T) {
			if tc.skipSystemAdmin {
				t.Skip(tc.systemAdminNotes)
			}
			r := gin.New()
			r.Use(withTenantAuthContext(true))
			v1 := r.Group("/api/v1")
			tc.mount(v1, newRBACGuards(&config.Config{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil))

			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			if w.Code == http.StatusForbidden {
				t.Fatalf("status = %d, want route guard to allow system admin; body=%s", w.Code, w.Body.String())
			}
		})
	}
}
