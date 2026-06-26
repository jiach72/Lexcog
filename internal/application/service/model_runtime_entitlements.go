package service

import (
	"context"

	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

func contextWithTenantModelRuntimeEntitlements(
	ctx context.Context,
	lexCommercial interfaces.LexCommercialService,
	tenantID uint64,
) context.Context {
	if lexCommercial == nil || tenantID == 0 {
		return ctx
	}
	if _, ok := types.ModelRuntimeEntitlementsFromContext(ctx); ok {
		return ctx
	}
	caps, err := lexCommercial.GetTenantCapabilities(ctx, tenantID)
	if err != nil {
		logger.Warnf(ctx, "Failed to load model runtime entitlements for tenant %d: %v", tenantID, err)
		return ctx
	}
	return types.WithModelRuntimeEntitlements(
		ctx,
		types.RuntimeEntitlementsFromCapabilities(tenantID, caps),
	)
}
