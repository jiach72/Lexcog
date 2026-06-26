package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
)

type registerByInviteUserService struct {
	interfaces.UserService
}

func (s *registerByInviteUserService) GetUserByEmail(context.Context, string) (*types.User, error) {
	return nil, nil
}

func (s *registerByInviteUserService) Register(context.Context, *types.RegisterRequest) (*types.User, error) {
	return &types.User{ID: "u-new", Email: "alice@example.com", Username: "alice"}, nil
}

type quotaRegisterInvitationService struct {
	interfaces.TenantInvitationService
	acceptErr error
}

func (s *quotaRegisterInvitationService) LookupByToken(context.Context, string) (*types.TenantInvitation, error) {
	return &types.TenantInvitation{
		ID:        123,
		TenantID:  42,
		Role:      types.TenantRoleViewer,
		ExpiresAt: time.Now().Add(time.Hour),
	}, nil
}

func (s *quotaRegisterInvitationService) AcceptByToken(context.Context, string, string) (*types.TenantMember, error) {
	return nil, s.acceptErr
}

func newRegisterByInviteQuotaRouter(h *AuthHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(errorCapture())
	r.POST("/auth/register-by-invite", h.RegisterByInvite)
	return r
}

func TestRegisterByInviteSurfacesCommercialQuotaError(t *testing.T) {
	h := NewAuthHandler(
		nil,
		&registerByInviteUserService{},
		nil,
		nil,
		&quotaRegisterInvitationService{
			acceptErr: apperrors.NewTooManyRequestsError("成员数量已达到当前套餐上限"),
		},
	)
	body, _ := json.Marshal(map[string]string{
		"token":    "valid-token",
		"email":    "alice@example.com",
		"username": "alice",
		"password": "secret123",
	})
	req := httptest.NewRequest(http.MethodPost, "/auth/register-by-invite", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	newRegisterByInviteQuotaRouter(h).ServeHTTP(w, req)

	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("quota errors must be surfaced as 429, got %d body=%s", w.Code, w.Body.String())
	}
}
