package middleware

import (
	"context"

	"github.com/Tencent/WeKnora/internal/config"
	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
)

type LexPermissionResourceIDResolver func(c *gin.Context) (string, error)

func LexPermissionResourceIDFromParam(param string) LexPermissionResourceIDResolver {
	return func(c *gin.Context) (string, error) {
		v := c.Param(param)
		if v == "" {
			return "", apperrors.NewBadRequestError("missing " + param + " in path")
		}
		return v, nil
	}
}

func RequireLexPermissionPolicy(
	resourceType string,
	permission string,
	resolveResourceID LexPermissionResourceIDResolver,
	evaluator interfaces.LexPermissionPolicyEvaluator,
	cfg *config.Config,
) gin.HandlerFunc {
	warnOnNilConfig(cfg)
	return func(c *gin.Context) {
		if evaluator == nil {
			c.Next()
			return
		}
		resourceID, err := resolveResourceID(c)
		if err != nil {
			_ = c.Error(err)
			c.Abort()
			return
		}

		ctx := c.Request.Context()
		enforcing := rbacEnforcementEnabled(cfg)
		decision, evalErr := evaluateLexPermissionPolicy(ctx, resourceType, resourceID, permission, evaluator)
		if evalErr != nil {
			if !enforcing {
				logger.Warnf(ctx, "[rbac] lex permission policy check failed (enforcement off): resource=%s/%s err=%v",
					resourceType, resourceID, evalErr)
				c.Next()
				return
			}
			logger.ErrorWithFields(ctx, evalErr, nil)
			_ = c.Error(apperrors.NewServiceUnavailableError("cannot verify access policy right now"))
			c.Abort()
			return
		}
		if decision == interfaces.LexPermissionDecisionDeny {
			if !enforcing {
				logger.Warnf(ctx, "[rbac] lex permission policy would deny (enforcement off): resource=%s/%s permission=%s",
					resourceType, resourceID, permission)
				c.Next()
				return
			}
			_ = c.Error(apperrors.NewForbiddenError("Permission denied by enterprise policy"))
			c.Abort()
			return
		}
		c.Next()
	}
}

func evaluateLexPermissionPolicy(
	ctx context.Context,
	resourceType string,
	resourceID string,
	permission string,
	evaluator interfaces.LexPermissionPolicyEvaluator,
) (interfaces.LexPermissionDecision, error) {
	tenantID, ok := types.TenantIDFromContext(ctx)
	if !ok || tenantID == 0 {
		return interfaces.LexPermissionDecisionNone, nil
	}
	userID, _ := types.UserIDFromContext(ctx)
	return evaluator.EvaluatePermissionPolicy(ctx, &interfaces.LexPermissionPolicyEvaluationInput{
		TenantID:      tenantID,
		UserID:        userID,
		TenantRole:    types.TenantRoleFromContext(ctx),
		DepartmentIDs: types.DepartmentIDsFromContext(ctx),
		ProjectIDs:    types.ProjectIDsFromContext(ctx),
		ResourceType:  resourceType,
		ResourceID:    resourceID,
		Permission:    permission,
	})
}
