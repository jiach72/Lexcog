package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
)

type quotaInvitationService struct {
	interfaces.TenantInvitationService
	acceptErr error
}

func (s *quotaInvitationService) Accept(context.Context, uint64, string) (*types.TenantMember, error) {
	return nil, s.acceptErr
}

func newTenantInvitationQuotaRouter(h *TenantInvitationHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(errorCapture())
	r.POST("/me/invitations/:inv_id/accept", func(c *gin.Context) {
		ctx := context.WithValue(c.Request.Context(), types.UserIDContextKey, "u-bob")
		c.Request = c.Request.WithContext(ctx)
		h.AcceptMyInvitation(c)
	})
	return r
}

func TestAcceptMyInvitationSurfacesCommercialQuotaError(t *testing.T) {
	h := &TenantInvitationHandler{
		invitationService: &quotaInvitationService{
			acceptErr: apperrors.NewTooManyRequestsError("成员数量已达到当前套餐上限"),
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/me/invitations/123/accept", nil)
	w := httptest.NewRecorder()

	newTenantInvitationQuotaRouter(h).ServeHTTP(w, req)

	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("quota errors must be surfaced as 429, got %d body=%s", w.Code, w.Body.String())
	}
}
